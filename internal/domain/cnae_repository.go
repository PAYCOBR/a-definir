package domain

// CNAERepository provides access to the list of high-risk CNAEs.
type CNAERepository interface {
	// IsRiskCNAE returns true if the normalized CNAE exists in the risk list.
	IsRiskCNAE(cnae string) bool
}
