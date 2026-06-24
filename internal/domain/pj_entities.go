package domain

type RiskLevel string

const (
	RiskLevelCritical RiskLevel = "CRITICAL"
	RiskLevelHigh     RiskLevel = "HIGH"
	RiskLevelMedium   RiskLevel = "MEDIUM"
	RiskLevelLow      RiskLevel = "LOW"
)

type PJVerificationRequest struct {
	Document string
}

type SignalSubject struct {
	TaxID string `json:"tax_id"`
	Name  string `json:"name"`
}

type PJSignal struct {
	Level       RiskLevel      `json:"level"`
	Code        string         `json:"code"`
	Description string         `json:"description"`
	Subject     *SignalSubject `json:"subject,omitempty"`
}

type PJAnalysisResult struct {
	RiskLevel RiskLevel  `json:"risk_level"`
	Signals   []PJSignal `json:"signals"`
}

type PJActiveMember struct {
	TaxID            string `json:"tax_id"`
	Name             string `json:"name"`
	Role             string `json:"role"`
	RelationshipType string `json:"relationship_type"`
	Since            string `json:"since"`
}

type PJLegalNature struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type PJRecord struct {
	LegalName     string           `json:"legal_name"`
	CompanyName   string           `json:"company_name"`
	TaxIDStatus   string           `json:"tax_id_status"`
	FoundedDate   string           `json:"founded_date"`
	Age           int              `json:"age"`
	LegalNature   PJLegalNature    `json:"legal_nature"`
	ActiveMembers []PJActiveMember `json:"active_members"`
}

type PJAuditTrail struct {
	BasicDataID        string `json:"basic_data_id"`
	KycID              string `json:"kyc_id"`
	OwnersKycID        string `json:"owners_kyc_id"`
	EconomicGroupKycID string `json:"economic_group_kyc_id"`
}

type PJVerificationResult struct {
	Analysis PJAnalysisResult
	Record   PJRecord
	Audit    PJAuditTrail
}

// BDC Raw Models
type EmpresasBasicData struct {
	TaxIdStatus  string `json:"TaxIdStatus"`
	FoundedDate  string `json:"FoundedDate"`
	Age          int    `json:"Age"`
	OfficialName string `json:"OfficialName"`
	TradeName    string `json:"TradeName"`
	LegalNature  struct {
		Code     string `json:"Code"`
		Activity string `json:"Activity"`
	} `json:"LegalNature"`
	Activities []struct {
		IsMain bool   `json:"IsMain"`
		Code   string `json:"Code"`
	} `json:"Activities"`
}

type EmpresasRelationship struct {
	RelationshipType      string `json:"RelationshipType"`
	RelationshipStartDate string `json:"RelationshipStartDate"`
	RelatedEntity         struct {
		Name  string `json:"Name"`
		TaxId string `json:"TaxId"`
	} `json:"RelatedEntity"`
	Role string `json:"Role"`
}

type EmpresasKycData struct {
	IsCurrentlyPEP   bool `json:"IsCurrentlyPEP"`
	SanctionsHistory []struct {
		MatchRate float64 `json:"MatchRate"`
	} `json:"SanctionsHistory"`
}

type EconomicGroupItem struct {
	DocNumber        string `json:"DocNumber"`
	DocType          string `json:"DocType"`
	IsCurrentlyPEP   bool   `json:"IsCurrentlyPEP"`
	SanctionsHistory []struct {
		MatchRate float64 `json:"MatchRate"`
	} `json:"SanctionsHistory"`
}

type BDCEmpresasResult struct {
	QueryId              string
	BasicData            *EmpresasBasicData
	CurrentRelationships []EmpresasRelationship
	KycData              *EmpresasKycData
	OwnersKyc            *EmpresasOwnersKyc
	EconomicGroupKyc     *EconomicGroupKycData
}

type EmpresasOwnersKyc struct {
	ActiveOwners         []string                   `json:"ActiveOwners"`
	InactiveOwners       []string                   `json:"InactiveOwners"`
	CompanyOwnersKycData map[string]EmpresasKycData `json:"CompanyOwnersKycData"`
	PeopleOwnersKycData  map[string]EmpresasKycData `json:"PeopleOwnersKycData"`
}

type EconomicGroupKycData struct {
	Companies []EconomicGroupItem
	People    []EconomicGroupItem
}
