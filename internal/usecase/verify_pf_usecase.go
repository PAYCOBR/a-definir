package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"strconv"

	"golang.org/x/sync/errgroup"

	"data-api/internal/domain"
)

type S3Client interface {
	FetchImage(ctx context.Context, u string) (*domain.ImageSource, error)
}

type BDCClient interface {
	ImageQuality(ctx context.Context, isFace bool, base64 string) (*domain.ImageQualityResult, string, error)
	Documentoscopy(ctx context.Context, frontBase64, backBase64 string) (*domain.DocoscopyResult, error)
	FaceMatch(ctx context.Context, baseBase64, matchBase64 string) (*domain.BiometricResult, string, error)
	KYC(ctx context.Context, document string, datasets []string) (*domain.KYCResult, error)
}

type VerifyPFUsecase struct {
	bdcClient BDCClient
	s3Client  S3Client
}

func NewVerifyPFUsecase(bdcClient BDCClient, s3Client S3Client) *VerifyPFUsecase {
	return &VerifyPFUsecase{
		bdcClient: bdcClient,
		s3Client:  s3Client,
	}
}

func (u *VerifyPFUsecase) Execute(ctx context.Context, req domain.VerificationRequest) (*domain.VerificationResult, error) {
	result := &domain.VerificationResult{
		Overall: domain.StatusOK,
		Compliance: domain.ComplianceResult{
			Status: domain.StatusOK,
		},
		Identity: domain.IdentityResult{
			DocumentStatus:  domain.StatusOK,
			BiometricStatus: domain.StatusOK,
		},
	}

	// 1. Local pre-flight: Resolve Images
	frontB64, err := u.resolveImage(ctx, req.DocumentImages.Front)
	if err != nil {
		return nil, err
	}
	backB64, err := u.resolveImage(ctx, req.DocumentImages.Back)
	if err != nil {
		return nil, err
	}
	selfieB64, err := u.resolveImage(ctx, req.Selfie)
	if err != nil {
		return nil, err
	}

	// 2. Image Quality (Parallel)
	g, gCtx := errgroup.WithContext(ctx)

	var frontIQ *domain.ImageQualityResult
	var frontIQAudit string
	g.Go(func() error {
		res, audit, err := u.bdcClient.ImageQuality(gCtx, false, frontB64)
		if err != nil {
			return err
		}
		frontIQ = res
		frontIQAudit = audit
		return nil
	})

	var backIQ *domain.ImageQualityResult
	g.Go(func() error {
		res, _, err := u.bdcClient.ImageQuality(gCtx, false, backB64)
		if err != nil {
			return err
		}
		backIQ = res
		return nil
	})

	var selfieIQ *domain.ImageQualityResult
	var selfieIQAudit string
	g.Go(func() error {
		res, audit, err := u.bdcClient.ImageQuality(gCtx, true, selfieB64)
		if err != nil {
			return err
		}
		selfieIQ = res
		selfieIQAudit = audit
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err // System Error
	}

	result.FrontImageQuality = *frontIQ
	result.BackImageQuality = *backIQ
	result.SelfieQuality = *selfieIQ
	result.Audit.FaceImageID = selfieIQAudit
	// Audit for documents doesn't map directly to front/back in openapi, usually DocumentImageID is a single field? We'll put front.
	result.Audit.DocumentImageID = frontIQAudit

	if frontIQ.Status != domain.StatusOK || backIQ.Status != domain.StatusOK || selfieIQ.Status != domain.StatusOK {
		result.Overall = domain.OverallStatus(result)
		return result, nil // Early short-circuit
	}

	// Resolve Front/Back (ADR 0011)
	resolvedFrontIQ, _, resolveStatus, _ := domain.ResolveDocumentFaces(*frontIQ, *backIQ)
	if resolveStatus != domain.StatusOK {
		result.FrontImageQuality.Status = resolveStatus
		result.Overall = domain.OverallStatus(result)
		return result, nil
	}

	// 3. Documentoscopy
	docRes, err := u.bdcClient.Documentoscopy(ctx, frontB64, backB64)
	if err != nil {
		return nil, err
	}
	result.Audit.DocumentscopyID = docRes.TicketID

	// Extract data
	result.Identity.Extracted = docRes.Extracted

	// Evaluate forensics
	var buckets []domain.ForensicBucket
	for codeStr := range docRes.ForensicValidations {
		code, err := strconv.Atoi(codeStr)
		if err != nil {
			continue // ignore non-numeric keys in forensics
		}
		if code == -733 { // Example mapping
			buckets = append(buckets, domain.BucketValidationError)
		} else if code < 0 {
			buckets = append(buckets, domain.BucketRefused)
		} else {
			buckets = append(buckets, domain.BucketApproved)
		}
	}
	result.Identity.DocumentStatus = domain.EvaluateForensics(buckets)
	result.Identity.DocumentValid = result.Identity.DocumentStatus == domain.StatusOK

	if result.Identity.DocumentStatus != domain.StatusOK {
		result.Overall = domain.OverallStatus(result)
		return result, nil
	}

	// 4. Biometrics
	baseImg := frontB64
	if !resolvedFrontIQ.ContainsFace && result.BackImageQuality.ContainsFace {
		baseImg = backB64 // the back image actually had the face
	}

	bioRes, bioAudit, err := u.bdcClient.FaceMatch(ctx, baseImg, selfieB64)
	if err != nil {
		return nil, err
	}
	result.Audit.BiometryID = bioAudit
	result.Identity.BiometricStatus = bioRes.Status
	result.Identity.BiometricMatch = bioRes.Match

	if result.Identity.BiometricStatus != domain.StatusOK {
		result.Overall = domain.OverallStatus(result)
		return result, nil
	}

	// 5. KYC
	kycRes, err := u.bdcClient.KYC(ctx, req.Document, []string{"political_involvement"})
	if err != nil {
		return nil, err
	}
	result.Audit.KycID = kycRes.QueryID

	if kycRes.IsPep {
		result.Compliance.Status = domain.StatusFailed
		result.Compliance.PoliticallyExposed = true
	} else {
		result.Compliance.Status = domain.StatusOK
	}

	result.Overall = domain.OverallStatus(result)
	return result, nil
}

func (u *VerifyPFUsecase) resolveImage(ctx context.Context, img domain.ImageSource) (string, error) {
	if img.Kind == domain.KindFile {
		return base64.StdEncoding.EncodeToString(img.Bytes), nil
	}
	if img.Kind == domain.KindS3URL {
		fetched, err := u.s3Client.FetchImage(ctx, img.S3URL)
		if err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(fetched.Bytes), nil
	}
	return "", errors.New("unknown image source kind")
}
