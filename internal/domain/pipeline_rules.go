package domain

// ResolveDocumentFaces returns (front, back, errorStatus)
// It uses ContainsFace to determine which image is the front (ADR 0011).
func ResolveDocumentFaces(img1, img2 ImageQualityResult) (ImageQualityResult, ImageQualityResult, StageStatus, string) {
	if img1.ContainsFace && img2.ContainsFace {
		// DA-0014: no back document image provided
		return img1, img2, StatusValidationError, "DA-0014"
	}
	if !img1.ContainsFace && !img2.ContainsFace {
		// DA-0013: no front document image provided
		return img1, img2, StatusValidationError, "DA-0013"
	}

	if img1.ContainsFace {
		return img1, img2, StatusOK, ""
	}
	return img2, img1, StatusOK, ""
}

// ForensicBucket defines the categorization of a forensic validation code
type ForensicBucket string

const (
	BucketValidationError ForensicBucket = "VALIDATION_ERROR"
	BucketSystemError     ForensicBucket = "SYSTEM_ERROR"
	BucketRefused         ForensicBucket = "REFUSED"
	BucketApproved        ForensicBucket = "APPROVED"
)

// EvaluateForensics takes a list of bucket evaluations and returns the aggregate StageStatus
// following ADR 0009 precedence.
func EvaluateForensics(buckets []ForensicBucket) StageStatus {
	hasSystem := false
	hasRefused := false

	for _, b := range buckets {
		if b == BucketValidationError {
			return StatusValidationError
		}
		if b == BucketSystemError {
			hasSystem = true
		}
		if b == BucketRefused {
			hasRefused = true
		}
	}

	if hasSystem {
		return StatusError
	}
	if hasRefused {
		return StatusRefused
	}
	return StatusOK
}

// OverallStatus derives the final overall status of the verification.
// Bypass carve-out (ADR 0032): when CheckImagesSkipped is true, image quality
// statuses are intentional SKIPs and do NOT contribute to overall failure.
func OverallStatus(res *VerificationResult) StageStatus {
	if !res.CheckImagesSkipped {
		if res.FrontImageQuality.Status != StatusOK ||
			res.BackImageQuality.Status != StatusOK ||
			res.SelfieQuality.Status != StatusOK {
			return getWorstStatus([]StageStatus{res.FrontImageQuality.Status, res.BackImageQuality.Status, res.SelfieQuality.Status})
		}
	}

	if res.Compliance.Status != StatusOK {
		return res.Compliance.Status
	}

	if res.Identity.DocumentStatus != StatusOK || res.Identity.BiometricStatus != StatusOK {
		return getWorstStatus([]StageStatus{res.Identity.DocumentStatus, res.Identity.BiometricStatus})
	}

	return StatusOK
}

func getWorstStatus(statuses []StageStatus) StageStatus {
	// Error > ValidationError > Refused/Failed
	for _, s := range statuses {
		if s == StatusError {
			return StatusError
		}
	}
	for _, s := range statuses {
		if s == StatusValidationError {
			return StatusValidationError
		}
	}
	for _, s := range statuses {
		if s == StatusFailed || s == StatusRefused {
			return StatusFailed
		}
	}
	return StatusFailed
}
