package domain

type EnvelopeStatus string

const (
	EnvelopeStatusSuccess EnvelopeStatus = "success"
	EnvelopeStatusError   EnvelopeStatus = "error"
)

type Envelope struct {
	Status  EnvelopeStatus `json:"status"`
	Message string         `json:"message"`
	Data    EnvelopeData   `json:"data"`
}

type EnvelopeData struct {
	Analysis       any              `json:"analysis,omitempty"`
	AnalysisResult []AnalysisResult `json:"analysis_result,omitempty"`
	Record         any              `json:"record,omitempty"`
	Document       any              `json:"document,omitempty"`
	Audit          any              `json:"audit,omitempty"`
}

type Document struct {
	DocumentType   string `json:"document_type,omitempty"`
	DocumentNumber string `json:"document_number,omitempty"`
	ExpeditionDate string `json:"expedition_date,omitempty"`
	UF             string `json:"uf,omitempty"`
	EmissionLocale string `json:"emission_locale,omitempty"`
	EmissionPlace  string `json:"emission_place,omitempty"`
	ValidDate      string `json:"valid_date,omitempty"`
}

type Record struct {
	CPF          string        `json:"cpf,omitempty"`
	RG           string        `json:"rg,omitempty"`
	Name         string        `json:"name,omitempty"`
	BirthDate    string        `json:"birth_date,omitempty"` // dd/mm/yyyy
	Gender       string        `json:"gender,omitempty"`
	MothersName  string        `json:"mothers_name,omitempty"`
	Age          int           `json:"age,omitempty"`
	CompanyName  string        `json:"company_name,omitempty"`
	LegalName    string        `json:"legal_name,omitempty"`
	Sponsorships *Sponsorships `json:"sponsorships,omitempty"`
}

type Sponsorships struct {
	Name        string `json:"name,omitempty"`
	TaxID       string `json:"tax_id,omitempty"` // CPF or CNPJ
	TaxIDNumber string `json:"tax_id_number,omitempty"`
}

type AnalysisResult struct {
	Code        string `json:"code,omitempty"`
	Description string `json:"description"`
}

type AuditTrail struct {
	BiometryID      string `json:"biometry_id"`
	KycID           string `json:"kyc_id"`
	KycEvidenceID   string `json:"kyc_evidence_id"`
	DocumentscopyID string `json:"documentscopy_id"`
	FaceImageID     string `json:"face_image_id"`
	DocumentImageID string `json:"document_image_id"`
}

type ImageValidationEnvelope struct {
	Status  EnvelopeStatus              `json:"status"`
	Message string                      `json:"message"`
	Data    ImageValidationEnvelopeData `json:"data"`
}

type ImageValidationEnvelopeData struct {
	Result         string   `json:"result"`
	ContainsFace   bool     `json:"contains_face"`
	AnalysisResult []string `json:"analysis_result"`
}
