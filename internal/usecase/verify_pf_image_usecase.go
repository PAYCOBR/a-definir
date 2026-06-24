package usecase

import (
	"context"
	"encoding/base64"
	"errors"

	"data-api/internal/domain"
)

type VerifyPFImageUsecase struct {
	bdcClient BDCClient
	s3Client  S3Client
}

func NewVerifyPFImageUsecase(bdcClient BDCClient, s3Client S3Client) *VerifyPFImageUsecase {
	return &VerifyPFImageUsecase{
		bdcClient: bdcClient,
		s3Client:  s3Client,
	}
}

func (u *VerifyPFImageUsecase) Execute(ctx context.Context, img domain.ImageSource, isFace bool) (*domain.ImageValidationEnvelopeData, error) {
	// 1. Resolve image source and run local pre-flight checks
	side := "image"
	if isFace {
		side = "face"
	}
	base64Str, valErrs, err := u.resolveImage(ctx, img, side)
	if err != nil {
		return nil, err
	}

	data := &domain.ImageValidationEnvelopeData{}

	if len(valErrs) > 0 {
		// Short-circuit: local validation failed
		data.Result = "rejected"
		data.AnalysisResult = valErrs
		return data, nil
	}

	// 2. Call BDC Image Quality
	iqRes, _, err := u.bdcClient.ImageQuality(ctx, isFace, base64Str)
	if err != nil {
		return nil, err
	}

	// 3. Prepare response
	data.ContainsFace = iqRes.ContainsFace
	data.AnalysisResult = iqRes.Feedback

	// Fallback logic if validation_Feedback is empty but flags indicate poor quality
	if len(data.AnalysisResult) == 0 {
		if iqRes.ImageIsBig {
			data.AnalysisResult = append(data.AnalysisResult, "[DA-0036] Image size is too big")
		}
		if iqRes.OverSizedImage {
			data.AnalysisResult = append(data.AnalysisResult, "[DA-0037] Image dimensions are too big")
		}
		if iqRes.DownSizedImage {
			data.AnalysisResult = append(data.AnalysisResult, "[DA-0038] Image dimensions are too short")
		}
		if iqRes.PoorImage {
			data.AnalysisResult = append(data.AnalysisResult, "[DA-0039] Image quality is too low")
		}
		// Deprecated: BDC frequently returns ImageDistanceOk: false even for valid images (verified via raw payload)
		// This validation is no longer necessary.
		// if !iqRes.ImageDistanceOk {
		// 	data.AnalysisResult = append(data.AnalysisResult, "[DA-0040] Inadequated subject distance")
		// }
	}

	// Determine Approved / Rejected
	// Rejection condition: any feedback is present or status != OK
	data.Result = "approved"
	if len(data.AnalysisResult) > 0 || iqRes.Status != domain.StatusOK {
		data.Result = "rejected"
	}

	return data, nil
}

func (u *VerifyPFImageUsecase) resolveImage(ctx context.Context, img domain.ImageSource, side string) (string, []string, error) {
	var imgBytes []byte
	if img.Kind == domain.KindFile {
		imgBytes = img.Bytes
	} else if img.Kind == domain.KindS3URL {
		fetched, err := u.s3Client.FetchImage(ctx, img.S3URL)
		if err != nil {
			return "", nil, err
		}
		imgBytes = fetched.Bytes
	} else {
		return "", nil, errors.New("unknown image source kind")
	}

	valErrs := domain.ValidateImageConstraints(imgBytes, side)
	if len(valErrs) > 0 {
		return "", valErrs, nil
	}

	return base64.StdEncoding.EncodeToString(imgBytes), nil, nil
}
