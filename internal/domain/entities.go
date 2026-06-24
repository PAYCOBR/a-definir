package domain

type ImageKind string

const (
	KindFile  ImageKind = "FILE"
	KindS3URL ImageKind = "S3_URL"
)

type ImageSource struct {
	Kind  ImageKind
	Bytes []byte
	S3URL string
}

type DocumentImages struct {
	Front ImageSource
	Back  ImageSource
}

type VerificationRequest struct {
	Document       string
	DocumentImages DocumentImages
	Selfie         ImageSource
	CheckImages    bool // when false, stages 1–2 (pre-flight validation + BDC image quality) are skipped (ADR 0032)
}

type StageStatus string

const (
	StatusOK              StageStatus = "OK"
	StatusFailed          StageStatus = "FAILED"
	StatusRefused         StageStatus = "REFUSED"
	StatusSkipped         StageStatus = "SKIPPED"
	StatusError           StageStatus = "ERROR"
	StatusValidationError StageStatus = "VALIDATION_ERROR"
)

type ComplianceResult struct {
	PoliticallyExposed bool
	Status             StageStatus
}

type ExtractedRecord struct {
	Name        string
	BirthDate   string
	Age         int
	MothersName string
	CPF         string
	RG          string
}

type ExtractedDocument struct {
	DocumentType   string
	DocumentNumber string
	ExpeditionDate string
	UF             string
	EmissionLocale string
	EmissionPlace  string
	ValidDate      string
}

type IdentityResult struct {
	DocumentValid     bool
	BiometricMatch    bool
	DocumentStatus    StageStatus
	BiometricStatus   StageStatus
	Extracted         ExtractedRecord
	DocumentExtracted ExtractedDocument
	ForensicMessages  []string
}

type ImageQualityResult struct {
	ImageIsBig     bool
	OverSizedImage bool
	DownSizedImage bool
	PoorImage      bool
	ContainsFace   bool
	// Deprecated: BDC frequently returns false positives. Do not use for validation.
	ImageDistanceOk bool
	ResultCode      int
	Status          StageStatus
	Feedback        []string // for poorImage validation_Feedback
}

type BiometricResult struct {
	Similarity    float64
	Match         bool
	Status        StageStatus
	ResultMessage string
}

type VerificationResult struct {
	FrontImageQuality  ImageQualityResult
	BackImageQuality   ImageQualityResult
	SelfieQuality      ImageQualityResult
	Compliance         ComplianceResult
	Identity           IdentityResult
	Audit              AuditTrail
	Overall            StageStatus
	CheckImagesSkipped bool // true when check_images=false was requested; distinguishes intentional SKIPPED from short-circuit SKIPPED (ADR 0032)
}

// Infrastructure integration types
type DocoscopyResult struct {
	TicketID            string
	Extracted           ExtractedRecord
	DocumentExtracted   ExtractedDocument
	ForensicValidations map[string]any
}

type KYCResult struct {
	QueryID string
	IsPep   bool
}
