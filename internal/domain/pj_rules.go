package domain

import (
	"errors"
	"strings"
	"time"
)

var ErrMissingBasicData = errors.New("provider data missing: basic_data or TaxIdStatus not returned")

func parseBDCDate(s string) (time.Time, error) {
	if len(s) == 10 {
		return time.Parse("2006-01-02", s)
	}
	return time.Parse(time.RFC3339, s)
}

func riskWeight(level RiskLevel) int {
	switch level {
	case RiskLevelCritical:
		return 4
	case RiskLevelHigh:
		return 3
	case RiskLevelMedium:
		return 2
	default:
		return 1
	}
}

func EvaluatePJSignals(bdc *BDCEmpresasResult, cnaeRepo CNAERepository) (PJAnalysisResult, error) {
	var signals []PJSignal
	now := time.Now()

	// Stage 1: Basic Data
	if bdc.BasicData == nil || bdc.BasicData.TaxIdStatus == "" {
		return PJAnalysisResult{}, ErrMissingBasicData
	}

	if bdc.BasicData.TaxIdStatus != "ATIVA" {
		signals = append(signals, PJSignal{Level: RiskLevelCritical, Code: "DA-0018", Description: "Company inactive"})
	}

	if bdc.BasicData.FoundedDate != "" {
		if t, err := parseBDCDate(bdc.BasicData.FoundedDate); err == nil {
			days := int(now.Sub(t).Hours() / 24)
			if days <= 30 {
				signals = append(signals, PJSignal{Level: RiskLevelHigh, Code: "DA-0023", Description: "Company age <= 1 month"})
			} else if days > 30 && days <= 180 {
				signals = append(signals, PJSignal{Level: RiskLevelMedium, Code: "DA-0024", Description: "Company age > 1 month and < 6 months"})
			}
		}
	}

	for _, act := range bdc.BasicData.Activities {
		norm := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(act.Code, "-", ""), "/", ""), ".", "")
		if risk, ok := cnaeRepo.GetRiskCNAE(norm); ok {
			signals = append(signals, PJSignal{Level: risk.Level, Code: "DA-0028", Description: "Company has CNAE classified as risk: [" + norm + "] " + risk.Description})
			break
		}
	}

	// Relationships
	nameMap := make(map[string]string)
	for _, rel := range bdc.CurrentRelationships {
		nameMap[rel.RelatedEntity.TaxId] = rel.RelatedEntity.Name
		if rel.RelationshipType == "QSA" {
			if rel.RelationshipStartDate != "" {
				if t, err := parseBDCDate(rel.RelationshipStartDate); err == nil {
					days := int(now.Sub(t).Hours() / 24)
					if days <= 90 {
						signals = append(signals, PJSignal{
							Level:       RiskLevelMedium,
							Code:        "DA-0033",
							Description: "Recent QSA change - new member joined in the last 90 days",
							Subject:     &SignalSubject{TaxID: rel.RelatedEntity.TaxId, Name: rel.RelatedEntity.Name},
						})
					}
				}
			}
		}
	}

	// Stage 2: KYC
	if bdc.KycData != nil {
		if bdc.KycData.IsCurrentlyPEP {
			signals = append(signals, PJSignal{Level: RiskLevelCritical, Code: "DA-0019", Description: "Company is PEP"})
		}
		for _, s := range bdc.KycData.SanctionsHistory {
			if s.MatchRate >= 95 {
				signals = append(signals, PJSignal{Level: RiskLevelCritical, Code: "DA-0020", Description: "Company has active sanction"})
				break
			}
		}
	}

	// Stage 3: Owners KYC
	if bdc.OwnersKyc != nil {
		checkOwnerGroup := func(group map[string]EmpresasKycData) {
			for doc, data := range group {
				name := nameMap[doc]
				if data.IsCurrentlyPEP {
					signals = append(signals, PJSignal{Level: RiskLevelCritical, Code: "DA-0021", Description: "Active owner is PEP", Subject: &SignalSubject{TaxID: doc, Name: name}})
				}
				for _, s := range data.SanctionsHistory {
					if s.MatchRate >= 95 {
						signals = append(signals, PJSignal{Level: RiskLevelCritical, Code: "DA-0022", Description: "Active owner has active sanction", Subject: &SignalSubject{TaxID: doc, Name: name}})
						break
					}
				}
			}
		}
		if bdc.OwnersKyc.CompanyOwnersKycData != nil {
			checkOwnerGroup(bdc.OwnersKyc.CompanyOwnersKycData)
		}
		if bdc.OwnersKyc.PeopleOwnersKycData != nil {
			checkOwnerGroup(bdc.OwnersKyc.PeopleOwnersKycData)
		}
	}

	// Stage 4: Economic Group
	if bdc.EconomicGroupKyc != nil {
		checkEconGroup := func(items []EconomicGroupItem) {
			for _, item := range items {
				if item.IsCurrentlyPEP {
					signals = append(signals, PJSignal{Level: RiskLevelHigh, Code: "DA-0027", Description: "Economic group member is PEP", Subject: &SignalSubject{TaxID: item.DocNumber}})
				} else {
					for _, s := range item.SanctionsHistory {
						if s.MatchRate >= 95 {
							signals = append(signals, PJSignal{Level: RiskLevelHigh, Code: "DA-0027", Description: "Economic group member is sanctioned", Subject: &SignalSubject{TaxID: item.DocNumber}})
							break
						}
					}
				}
			}
		}
		checkEconGroup(bdc.EconomicGroupKyc.Companies)
		checkEconGroup(bdc.EconomicGroupKyc.People)
	}

	if signals == nil {
		signals = []PJSignal{}
	}

	// Aggregate
	risk := RiskLevelLow
	for _, s := range signals {
		if riskWeight(s.Level) > riskWeight(risk) {
			risk = s.Level
		}
	}

	return PJAnalysisResult{
		RiskLevel: risk,
		Signals:   signals,
	}, nil
}

func ExtractPJRecord(bdc *BDCEmpresasResult) PJRecord {
	rec := PJRecord{}
	if bdc.BasicData != nil {
		rec.LegalName = bdc.BasicData.OfficialName
		rec.CompanyName = bdc.BasicData.TradeName
		rec.TaxIDStatus = bdc.BasicData.TaxIdStatus
		rec.FoundedDate = bdc.BasicData.FoundedDate
		rec.Age = bdc.BasicData.Age
		rec.LegalNature = PJLegalNature{
			Code:        bdc.BasicData.LegalNature.Code,
			Description: bdc.BasicData.LegalNature.Activity,
		}
	}

	seen := make(map[string]bool)
	if rec.ActiveMembers == nil {
		rec.ActiveMembers = []PJActiveMember{}
	}

	for _, rel := range bdc.CurrentRelationships {
		if rel.RelationshipType == "QSA" || rel.RelationshipType == "REPRESENTANTELEGAL" {
			rec.ActiveMembers = append(rec.ActiveMembers, PJActiveMember{
				TaxID:            rel.RelatedEntity.TaxId,
				Name:             rel.RelatedEntity.Name,
				Role:             rel.Role,
				RelationshipType: rel.RelationshipType,
				Since:            rel.RelationshipStartDate,
			})
			seen[rel.RelatedEntity.TaxId] = true
		}
	}

	if bdc.OwnersKyc != nil {
		for _, doc := range bdc.OwnersKyc.ActiveOwners {
			if !seen[doc] {
				rec.ActiveMembers = append(rec.ActiveMembers, PJActiveMember{
					TaxID: doc,
				})
				seen[doc] = true
			}
		}
	}

	return rec
}
