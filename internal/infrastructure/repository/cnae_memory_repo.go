package repository

import "data-api/internal/domain"

type cnaeMemoryRepo struct {
	riskMap map[string]string
}

func NewCNAEMemoryRepository() domain.CNAERepository {
	return &cnaeMemoryRepo{
		riskMap: map[string]string{
			"6492100": "Securitização de créditos",
			"6499902": "Sociedades de fomento comercial (factoring)",
			"6499999": "Outras intermediações financeiras",
			"6612200": "Corretoras de títulos",
			"6619302": "Correspondentes de instituições financeiras",
			"4711301": "Supermercados",
			"4711302": "Hipermercados",
			"6810201": "Compra e venda de imóveis próprios",
			"7112000": "Serviços de engenharia",
			"4120400": "Construção de edifícios",
			"4511101": "Comércio a varejo de veículos novos",
			"4511102": "Comércio a varejo de veículos usados",
			"7311400": "Agências de publicidade",
			"7490104": "Intermediação e agenciamento",
		},
	}
}

func (r *cnaeMemoryRepo) GetRiskCNAE(cnae string) (string, bool) {
	desc, ok := r.riskMap[cnae]
	return desc, ok
}
