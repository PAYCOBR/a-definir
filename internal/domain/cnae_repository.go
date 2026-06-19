package domain

type CNAERisk struct {
	Description string
	Level       RiskLevel
}

// CNAERepository provides access to the list of risk CNAEs.
type CNAERepository interface {
	// GetRiskCNAE returns the risk classification and true if the normalized CNAE exists in the list.
	GetRiskCNAE(cnae string) (CNAERisk, bool)
}
