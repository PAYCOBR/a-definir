package repository

import "data-api/internal/domain"

type cnaeMemoryRepo struct {
	riskMap map[string]bool
}

func NewCNAEMemoryRepository() domain.CNAERepository {
	repo := &cnaeMemoryRepo{
		riskMap: make(map[string]bool),
	}
	
	// Initial list from COAF/BACEN/CVM (ADR 0028)
	// Formatted without punctuation (only digits).
	riskCodes := []string{
		"6492100", // Securitização de créditos
		"6499902", // Sociedades de fomento comercial (factoring)
		"6499999", // Outras intermediações financeiras
		"6612200", // Corretoras de títulos
		"6619302", // Correspondentes de instituições financeiras
		"4711301", // Supermercados
		"4711302", // Hipermercados
		"6810201", // Compra e venda de imóveis próprios
		"7112000", // Serviços de engenharia
		"4120400", // Construção de edifícios
		"4511101", // Comércio a varejo de veículos novos
		"4511102", // Comércio a varejo de veículos usados
		"7311400", // Agências de publicidade
		"7490104", // Intermediação e agenciamento
	}

	for _, code := range riskCodes {
		repo.riskMap[code] = true
	}

	return repo
}

func (r *cnaeMemoryRepo) IsRiskCNAE(cnae string) bool {
	return r.riskMap[cnae]
}
