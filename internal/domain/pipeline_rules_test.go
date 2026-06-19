package domain_test

import (
	"testing"

	"data-api/internal/domain"
)

func TestResolveDocumentFaces(t *testing.T) {
	tests := []struct {
		name         string
		img1         domain.ImageQualityResult
		img2         domain.ImageQualityResult
		wantFront    domain.ImageQualityResult
		wantBack     domain.ImageQualityResult
		wantStatus   domain.StageStatus
		wantAuditMsg string
	}{
		{
			name:         "Both contain face",
			img1:         domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			img2:         domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			wantFront:    domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			wantBack:     domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			wantStatus:   domain.StatusValidationError,
			wantAuditMsg: "DA-0014",
		},
		{
			name:         "Neither contains face",
			img1:         domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			img2:         domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			wantFront:    domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			wantBack:     domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			wantStatus:   domain.StatusValidationError,
			wantAuditMsg: "DA-0013",
		},
		{
			name:         "img1 contains face",
			img1:         domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			img2:         domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			wantFront:    domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			wantBack:     domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			wantStatus:   domain.StatusOK,
			wantAuditMsg: "",
		},
		{
			name:         "img2 contains face (inverted sides)",
			img1:         domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			img2:         domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			wantFront:    domain.ImageQualityResult{ContainsFace: true, Status: domain.StatusOK},
			wantBack:     domain.ImageQualityResult{ContainsFace: false, Status: domain.StatusOK},
			wantStatus:   domain.StatusOK,
			wantAuditMsg: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotFront, gotBack, gotStatus, gotAuditMsg := domain.ResolveDocumentFaces(tt.img1, tt.img2)
			if gotStatus != tt.wantStatus {
				t.Errorf("ResolveDocumentFaces() gotStatus = %v, want %v", gotStatus, tt.wantStatus)
			}
			if gotAuditMsg != tt.wantAuditMsg {
				t.Errorf("ResolveDocumentFaces() gotAuditMsg = %v, want %v", gotAuditMsg, tt.wantAuditMsg)
			}
			if gotFront.ContainsFace != tt.wantFront.ContainsFace {
				t.Errorf("ResolveDocumentFaces() gotFront.ContainsFace = %v, want %v", gotFront.ContainsFace, tt.wantFront.ContainsFace)
			}
			if gotBack.ContainsFace != tt.wantBack.ContainsFace {
				t.Errorf("ResolveDocumentFaces() gotBack.ContainsFace = %v, want %v", gotBack.ContainsFace, tt.wantBack.ContainsFace)
			}
		})
	}
}

func TestEvaluateForensics(t *testing.T) {
	tests := []struct {
		name    string
		buckets []domain.ForensicBucket
		want    domain.StageStatus
	}{
		{
			name:    "All approved",
			buckets: []domain.ForensicBucket{domain.BucketApproved, domain.BucketApproved},
			want:    domain.StatusOK,
		},
		{
			name:    "One validation error",
			buckets: []domain.ForensicBucket{domain.BucketApproved, domain.BucketValidationError},
			want:    domain.StatusValidationError,
		},
		{
			name:    "Validation error beats system error and refused",
			buckets: []domain.ForensicBucket{domain.BucketSystemError, domain.BucketRefused, domain.BucketValidationError},
			want:    domain.StatusValidationError,
		},
		{
			name:    "System error beats refused",
			buckets: []domain.ForensicBucket{domain.BucketApproved, domain.BucketRefused, domain.BucketSystemError},
			want:    domain.StatusError,
		},
		{
			name:    "Refused over approved",
			buckets: []domain.ForensicBucket{domain.BucketApproved, domain.BucketRefused},
			want:    domain.StatusRefused,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.EvaluateForensics(tt.buckets); got != tt.want {
				t.Errorf("EvaluateForensics() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOverallStatus(t *testing.T) {
	tests := []struct {
		name string
		res  domain.VerificationResult
		want domain.StageStatus
	}{
		{
			name: "All OK",
			res: domain.VerificationResult{
				FrontImageQuality: domain.ImageQualityResult{Status: domain.StatusOK},
				BackImageQuality:  domain.ImageQualityResult{Status: domain.StatusOK},
				SelfieQuality:     domain.ImageQualityResult{Status: domain.StatusOK},
				Compliance:        domain.ComplianceResult{Status: domain.StatusOK},
				Identity: domain.IdentityResult{
					DocumentStatus:  domain.StatusOK,
					BiometricStatus: domain.StatusOK,
				},
			},
			want: domain.StatusOK,
		},
		{
			name: "Image Quality Error skips rest",
			res: domain.VerificationResult{
				FrontImageQuality: domain.ImageQualityResult{Status: domain.StatusValidationError},
				BackImageQuality:  domain.ImageQualityResult{Status: domain.StatusOK},
				SelfieQuality:     domain.ImageQualityResult{Status: domain.StatusOK},
				Compliance:        domain.ComplianceResult{Status: domain.StatusOK},
				Identity:          domain.IdentityResult{DocumentStatus: domain.StatusOK, BiometricStatus: domain.StatusOK},
			},
			want: domain.StatusValidationError,
		},
		{
			name: "Compliance Failed",
			res: domain.VerificationResult{
				FrontImageQuality: domain.ImageQualityResult{Status: domain.StatusOK},
				BackImageQuality:  domain.ImageQualityResult{Status: domain.StatusOK},
				SelfieQuality:     domain.ImageQualityResult{Status: domain.StatusOK},
				Compliance:        domain.ComplianceResult{Status: domain.StatusFailed},
				Identity:          domain.IdentityResult{DocumentStatus: domain.StatusOK, BiometricStatus: domain.StatusOK},
			},
			want: domain.StatusFailed,
		},
		{
			name: "Identity Failed beats Compliance OK",
			res: domain.VerificationResult{
				FrontImageQuality: domain.ImageQualityResult{Status: domain.StatusOK},
				BackImageQuality:  domain.ImageQualityResult{Status: domain.StatusOK},
				SelfieQuality:     domain.ImageQualityResult{Status: domain.StatusOK},
				Compliance:        domain.ComplianceResult{Status: domain.StatusOK},
				Identity:          domain.IdentityResult{DocumentStatus: domain.StatusRefused, BiometricStatus: domain.StatusOK},
			},
			want: domain.StatusFailed, // getWorstStatus returns StatusFailed for Refused
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := domain.OverallStatus(&tt.res); got != tt.want {
				t.Errorf("OverallStatus() = %v, want %v", got, tt.want)
			}
		})
	}
}
