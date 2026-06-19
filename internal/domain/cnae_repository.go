package domain

// CNAERepository provides access to the list of high-risk CNAEs.
type CNAERepository interface {
	// GetRiskCNAE returns the description and true if the normalized CNAE exists in the risk list.
	GetRiskCNAE(cnae string) (string, bool)
}
