package repository

import "data-api/internal/domain"

type cnaeMemoryRepo struct {
	riskMap map[string]domain.CNAERisk
}

func NewCNAEMemoryRepository() domain.CNAERepository {
	return &cnaeMemoryRepo{
		riskMap: map[string]domain.CNAERisk{
			"6492100": {Description: "Securitização de créditos", Level: domain.RiskLevelHigh},
			"6499902": {Description: "Sociedades de fomento comercial (factoring)", Level: domain.RiskLevelHigh},
			"6499999": {Description: "Outras intermediações financeiras", Level: domain.RiskLevelHigh},
			"6612200": {Description: "Corretoras de títulos", Level: domain.RiskLevelHigh},
			"6619302": {Description: "Correspondentes de instituições financeiras", Level: domain.RiskLevelHigh},
			"4711301": {Description: "Supermercados", Level: domain.RiskLevelHigh},
			"4711302": {Description: "Hipermercados", Level: domain.RiskLevelHigh},
			"6810201": {Description: "Compra e venda de imóveis próprios", Level: domain.RiskLevelHigh},
			"7112000": {Description: "Serviços de engenharia", Level: domain.RiskLevelHigh},
			"4120400": {Description: "Construção de edifícios", Level: domain.RiskLevelHigh},
			"4511101": {Description: "Comércio a varejo de veículos novos", Level: domain.RiskLevelHigh},
			"4511102": {Description: "Comércio a varejo de veículos usados", Level: domain.RiskLevelHigh},
			"7311400": {Description: "Agências de publicidade", Level: domain.RiskLevelHigh},
			"7490104": {Description: "Intermediação e agenciamento", Level: domain.RiskLevelHigh},
		},
	}
}

func (r *cnaeMemoryRepo) GetRiskCNAE(cnae string) (domain.CNAERisk, bool) {
	risk, ok := r.riskMap[cnae]
	return risk, ok
}
