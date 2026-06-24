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
	Documentoscopy(ctx context.Context, cpf string, frontBase64, backBase64 string) (*domain.DocoscopyResult, error)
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
	var allValErrs []string

	frontB64, fErrs, err := u.resolveImage(ctx, req.DocumentImages.Front, "front")
	if err != nil {
		return nil, err
	}
	allValErrs = append(allValErrs, fErrs...)

	backB64, bErrs, err := u.resolveImage(ctx, req.DocumentImages.Back, "back")
	if err != nil {
		return nil, err
	}
	allValErrs = append(allValErrs, bErrs...)

	selfieB64, sErrs, err := u.resolveImage(ctx, req.Selfie, "selfie")
	if err != nil {
		return nil, err
	}
	allValErrs = append(allValErrs, sErrs...)

	if len(allValErrs) > 0 {
		result.Overall = domain.StatusValidationError
		result.Identity.ForensicMessages = allValErrs
		return result, nil
	}

	// The base image for biometrics defaults to front. When check_images=true,
	// this may be swapped after containsFace resolution (ADR 0011).
	baseB64 := frontB64

	if req.CheckImages {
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
			return nil, err
		}

		result.FrontImageQuality = *frontIQ
		result.BackImageQuality = *backIQ
		result.SelfieQuality = *selfieIQ
		result.Audit.FaceImageID = selfieIQAudit
		result.Audit.DocumentImageID = frontIQAudit

		if frontIQ.Status != domain.StatusOK || backIQ.Status != domain.StatusOK || selfieIQ.Status != domain.StatusOK {
			result.Overall = domain.OverallStatus(result)
			return result, nil
		}

		// Resolve Front/Back via containsFace (ADR 0011)
		resolvedFrontIQ, _, resolveStatus, _ := domain.ResolveDocumentFaces(*frontIQ, *backIQ)
		if resolveStatus != domain.StatusOK {
			result.FrontImageQuality.Status = resolveStatus
			result.Overall = domain.OverallStatus(result)
			return result, nil
		}
		if resolvedFrontIQ.ContainsFace && result.BackImageQuality.ContainsFace {
			baseB64 = frontB64
		} else if !resolvedFrontIQ.ContainsFace {
			baseB64 = backB64
		}
	} else {
		// Stages 1–2 intentionally skipped (ADR 0032).
		// Image quality statuses remain zero-value; mark result for overall carve-out.
		result.FrontImageQuality.Status = domain.StatusSkipped
		result.BackImageQuality.Status = domain.StatusSkipped
		result.SelfieQuality.Status = domain.StatusSkipped
		result.CheckImagesSkipped = true
		// baseB64 stays as frontB64 — position trusted as submitted.
	}

	// 3. Documentoscopy
	docRes, err := u.bdcClient.Documentoscopy(ctx, req.Document, frontB64, backB64)
	if err != nil {
		return nil, err
	}
	result.Audit.DocumentscopyID = docRes.TicketID

	// Extract data
	result.Identity.Extracted = docRes.Extracted
	result.Identity.DocumentExtracted = docRes.DocumentExtracted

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

	// 4. Biometrics — baseB64 was set above: either resolved via containsFace
	// (check_images=true) or taken as-submitted front (check_images=false, ADR 0032).
	bioRes, bioAudit, err := u.bdcClient.FaceMatch(ctx, baseB64, selfieB64)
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

func (u *VerifyPFUsecase) resolveImage(ctx context.Context, img domain.ImageSource, side string) (string, []string, error) {
	var imgBytes []byte
	switch img.Kind {
	case domain.KindFile:
		imgBytes = img.Bytes
	case domain.KindS3URL:
		fetched, err := u.s3Client.FetchImage(ctx, img.S3URL)
		if err != nil {
			return "", nil, err
		}
		imgBytes = fetched.Bytes
	default:
		return "", nil, errors.New("unknown image source kind")
	}

	valErrs := domain.ValidateImageConstraints(imgBytes, side)
	if len(valErrs) > 0 {
		return "", valErrs, nil
	}

	return base64.StdEncoding.EncodeToString(imgBytes), nil, nil
}
