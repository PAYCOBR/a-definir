package usecase_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"data-api/internal/domain"
	"data-api/internal/usecase"
)

var validTestImageBytes []byte

func init() {
	validTestImageBytes, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAACklEQVR4nGMAAQAABQABDQottAAAAABJRU5ErkJggg==")
}

// --- Mocks ---

type mockS3Client struct {
	FetchImageFunc func(ctx context.Context, u string) (*domain.ImageSource, error)
}

func (m *mockS3Client) FetchImage(ctx context.Context, u string) (*domain.ImageSource, error) {
	if m.FetchImageFunc != nil {
		return m.FetchImageFunc(ctx, u)
	}
	return &domain.ImageSource{Kind: domain.KindS3URL, Bytes: append(validTestImageBytes, []byte("mock-image")...)}, nil
}

type mockBDCClient struct {
	ImageQualityFunc   func(ctx context.Context, isFace bool, base64 string) (*domain.ImageQualityResult, string, error)
	DocumentoscopyFunc func(ctx context.Context, cpf string, frontBase64, backBase64 string) (*domain.DocoscopyResult, error)
	FaceMatchFunc      func(ctx context.Context, baseBase64, matchBase64 string) (*domain.BiometricResult, string, error)
	KYCFunc            func(ctx context.Context, document string, datasets []string) (*domain.KYCResult, error)
}

func (m *mockBDCClient) ImageQuality(ctx context.Context, isFace bool, base64 string) (*domain.ImageQualityResult, string, error) {
	if m.ImageQualityFunc != nil {
		return m.ImageQualityFunc(ctx, isFace, base64)
	}
	// Default to valid, no face (unless specified by test)
	return &domain.ImageQualityResult{Status: domain.StatusOK, ContainsFace: false}, "iq-audit", nil
}

func (m *mockBDCClient) Documentoscopy(ctx context.Context, cpf string, frontBase64, backBase64 string) (*domain.DocoscopyResult, error) {
	if m.DocumentoscopyFunc != nil {
		return m.DocumentoscopyFunc(ctx, cpf, frontBase64, backBase64)
	}
	return &domain.DocoscopyResult{
		TicketID: "doc-audit",
		Extracted: domain.ExtractedRecord{
			Name: "John Doe",
		},
		ForensicValidations: map[string]any{},
	}, nil
}

func (m *mockBDCClient) FaceMatch(ctx context.Context, baseBase64, matchBase64 string) (*domain.BiometricResult, string, error) {
	if m.FaceMatchFunc != nil {
		return m.FaceMatchFunc(ctx, baseBase64, matchBase64)
	}
	return &domain.BiometricResult{Status: domain.StatusOK, Match: true}, "bio-audit", nil
}

func (m *mockBDCClient) KYC(ctx context.Context, document string, datasets []string) (*domain.KYCResult, error) {
	if m.KYCFunc != nil {
		return m.KYCFunc(ctx, document, datasets)
	}
	return &domain.KYCResult{QueryID: "kyc-audit", IsPep: false}, nil
}

// --- Tests ---

func TestVerifyPFUsecase_Execute(t *testing.T) {
	tests := []struct {
		name                   string
		req                    domain.VerificationRequest
		setupMocks             func(*mockBDCClient, *mockS3Client)
		wantOverall            domain.StageStatus
		wantErr                bool
		wantName               string
		wantPep                bool
		wantCheckImagesSkipped bool
	}{
		{
			name: "Happy Path - All Approved",
			req: domain.VerificationRequest{
				Document: "12345678909",
				DocumentImages: domain.DocumentImages{
					Front: domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("front")...)},
					Back:  domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("back")...)},
				},
				Selfie:      domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("selfie")...)},
				CheckImages: true,
			},
			setupMocks: func(bdc *mockBDCClient, s3 *mockS3Client) {
				bdc.ImageQualityFunc = func(ctx context.Context, isFace bool, base64Str string) (*domain.ImageQualityResult, string, error) {
					decoded, _ := base64.StdEncoding.DecodeString(base64Str)
					hasFace := bytes.Contains(decoded, []byte("front"))
					return &domain.ImageQualityResult{Status: domain.StatusOK, ContainsFace: hasFace}, "iq-audit", nil
				}
			},
			wantOverall: domain.StatusOK,
			wantErr:     false,
			wantName:    "John Doe",
			wantPep:     false,
		},
		{
			name: "Inverted Document Sides - Back has Face",
			req: domain.VerificationRequest{
				Document: "12345678909",
				DocumentImages: domain.DocumentImages{
					Front: domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("front")...)},
					Back:  domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("back")...)},
				},
				Selfie:      domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("selfie")...)},
				CheckImages: true,
			},
			setupMocks: func(bdc *mockBDCClient, s3 *mockS3Client) {
				bdc.ImageQualityFunc = func(ctx context.Context, isFace bool, base64Str string) (*domain.ImageQualityResult, string, error) {
					decoded, _ := base64.StdEncoding.DecodeString(base64Str)
					hasFace := bytes.Contains(decoded, []byte("back"))
					return &domain.ImageQualityResult{Status: domain.StatusOK, ContainsFace: hasFace}, "iq-audit", nil
				}
			},
			wantOverall: domain.StatusOK,
			wantErr:     false,
			wantName:    "John Doe",
			wantPep:     false,
		},
		{
			name: "KYC Fails - Politically Exposed Person",
			req: domain.VerificationRequest{
				Document: "12345678909",
				DocumentImages: domain.DocumentImages{
					Front: domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("front")...)},
					Back:  domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("back")...)},
				},
				Selfie:      domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("selfie")...)},
				CheckImages: true,
			},
			setupMocks: func(bdc *mockBDCClient, s3 *mockS3Client) {
				bdc.ImageQualityFunc = func(ctx context.Context, isFace bool, base64Str string) (*domain.ImageQualityResult, string, error) {
					decoded, _ := base64.StdEncoding.DecodeString(base64Str)
					hasFace := bytes.Contains(decoded, []byte("front"))
					return &domain.ImageQualityResult{Status: domain.StatusOK, ContainsFace: hasFace}, "iq-audit", nil
				}
				bdc.KYCFunc = func(ctx context.Context, document string, datasets []string) (*domain.KYCResult, error) {
					return &domain.KYCResult{QueryID: "kyc-audit", IsPep: true}, nil
				}
			},
			wantOverall: domain.StatusFailed,
			wantErr:     false,
			wantName:    "John Doe",
			wantPep:     true,
		},
		{
			name: "Forensic Validation Error",
			req: domain.VerificationRequest{
				Document: "12345678909",
				DocumentImages: domain.DocumentImages{
					Front: domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("front")...)},
					Back:  domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("back")...)},
				},
				Selfie:      domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("selfie")...)},
				CheckImages: true,
			},
			setupMocks: func(bdc *mockBDCClient, s3 *mockS3Client) {
				bdc.ImageQualityFunc = func(ctx context.Context, isFace bool, base64Str string) (*domain.ImageQualityResult, string, error) {
					decoded, _ := base64.StdEncoding.DecodeString(base64Str)
					hasFace := bytes.Contains(decoded, []byte("front"))
					return &domain.ImageQualityResult{Status: domain.StatusOK, ContainsFace: hasFace}, "iq-audit", nil
				}
				bdc.DocumentoscopyFunc = func(ctx context.Context, cpf string, front, back string) (*domain.DocoscopyResult, error) {
					return &domain.DocoscopyResult{
						TicketID: "doc-audit",
						ForensicValidations: map[string]any{
							"-733": "Validation error code",
						},
					}, nil
				}
			},
			wantOverall: domain.StatusValidationError,
			wantErr:     false,
			wantName:    "",
			wantPep:     false,
		},
		{
			name: "System Error on S3 Fetch",
			req: domain.VerificationRequest{
				Document: "12345678909",
				DocumentImages: domain.DocumentImages{
					Front: domain.ImageSource{Kind: domain.KindS3URL, S3URL: "s3://internal/front.jpg"},
					Back:  domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("back")...)},
				},
				Selfie:      domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("selfie")...)},
				CheckImages: true,
			},
			setupMocks: func(bdc *mockBDCClient, s3 *mockS3Client) {
				s3.FetchImageFunc = func(ctx context.Context, u string) (*domain.ImageSource, error) {
					return nil, errors.New("s3 connection timeout")
				}
			},
			wantErr: true,
		},
		{
			// ADR 0032: check_images=false skips stages 1–2; overall must still be OK
			// when downstream stages pass. ImageQuality mock must NOT be called.
			name: "Bypass check_images=false - Overall OK, image quality SKIPPED",
			req: domain.VerificationRequest{
				Document: "12345678909",
				DocumentImages: domain.DocumentImages{
					Front: domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("front")...)},
					Back:  domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("back")...)},
				},
				Selfie:      domain.ImageSource{Kind: domain.KindFile, Bytes: append(validTestImageBytes, []byte("selfie")...)},
				CheckImages: false,
			},
			setupMocks: func(bdc *mockBDCClient, s3 *mockS3Client) {
				bdc.ImageQualityFunc = func(ctx context.Context, isFace bool, base64Str string) (*domain.ImageQualityResult, string, error) {
					// must not be called when CheckImages=false
					return nil, "", errors.New("ImageQuality should not be called when check_images=false")
				}
			},
			wantOverall:            domain.StatusOK,
			wantErr:                false,
			wantName:               "John Doe",
			wantPep:                false,
			wantCheckImagesSkipped: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s3Mock := &mockS3Client{}
			bdcMock := &mockBDCClient{}
			if tt.setupMocks != nil {
				tt.setupMocks(bdcMock, s3Mock)
			}

			uc := usecase.NewVerifyPFUsecase(bdcMock, s3Mock)

			res, err := uc.Execute(context.Background(), tt.req)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return // we expected an error, test passes
			}

			if res.Overall != tt.wantOverall {
				t.Errorf("Overall = %v, want %v", res.Overall, tt.wantOverall)
			}
			if res.CheckImagesSkipped != tt.wantCheckImagesSkipped {
				t.Errorf("CheckImagesSkipped = %v, want %v", res.CheckImagesSkipped, tt.wantCheckImagesSkipped)
			}
			if res.Identity.Extracted.Name != tt.wantName {
				t.Errorf("Name = %v, want %v", res.Identity.Extracted.Name, tt.wantName)
			}
			if res.Compliance.PoliticallyExposed != tt.wantPep {
				t.Errorf("PoliticallyExposed = %v, want %v", res.Compliance.PoliticallyExposed, tt.wantPep)
			}
		})
	}
}
