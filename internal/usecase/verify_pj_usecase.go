package usecase

import (
	"context"
	"fmt"

	"data-api/internal/client"
	"data-api/internal/domain"
)

type VerifyPJUsecase struct {
	bdcClient *client.BDCClient
	cnaeRepo  domain.CNAERepository
}

func NewVerifyPJUsecase(bdcClient *client.BDCClient, cnaeRepo domain.CNAERepository) *VerifyPJUsecase {
	return &VerifyPJUsecase{
		bdcClient: bdcClient,
		cnaeRepo:  cnaeRepo,
	}
}

func (u *VerifyPJUsecase) Execute(ctx context.Context, req domain.PJVerificationRequest) (*domain.PJVerificationResult, error) {
	// Stage 1: basic_data + relationships. Must run first according to rules.md implementation guidance.
	stage1Res, err := u.bdcClient.Empresas(ctx, req.Document, []string{"basic_data", "relationships"})
	if err != nil {
		return nil, fmt.Errorf("stage 1 (basic_data, relationships) failed: %w", err)
	}

	var kycRes, ownersRes, econRes *domain.BDCEmpresasResult
	kycRes, err = u.bdcClient.Empresas(ctx, req.Document, []string{"kyc"})
	if err != nil {
		return nil, fmt.Errorf("stage 2 (kyc) failed: %w", err)
	}
	ownersRes, err = u.bdcClient.Empresas(ctx, req.Document, []string{"owners_kyc"})
	if err != nil {
		return nil, fmt.Errorf("stage 3 (kyc) failed: %w", err)
	}
	econRes, err = u.bdcClient.Empresas(ctx, req.Document, []string{"economic_group_kyc"})
	if err != nil {
		return nil, fmt.Errorf("stage 4 (economic_group_kyc) failed: %w", err)
	}
	// Stages 2, 3, 4 run concurrently
	// g, gCtx := errgroup.WithContext(ctx)

	// // Stage 2: kyc
	// g.Go(func() error {
	// 	res, err := u.bdcClient.Empresas(gCtx, req.Document, []string{"kyc"})
	// 	if err != nil {
	// 		return fmt.Errorf("stage 2 (kyc) failed: %w", err)
	// 	}
	// 	kycRes = res
	// 	return nil
	// })

	// // Stage 3: owners_kyc
	// g.Go(func() error {
	// 	res, err := u.bdcClient.Empresas(gCtx, req.Document, []string{"owners_kyc"})
	// 	if err != nil {
	// 		return fmt.Errorf("stage 3 (owners_kyc) failed: %w", err)
	// 	}
	// 	ownersRes = res
	// 	return nil
	// })

	// // Stage 4: economic_group_kyc
	// g.Go(func() error {
	// 	res, err := u.bdcClient.Empresas(gCtx, req.Document, []string{"economic_group_kyc"})
	// 	if err != nil {
	// 		return fmt.Errorf("stage 4 (economic_group_kyc) failed: %w", err)
	// 	}
	// 	econRes = res
	// 	return nil
	// })

	// if err := g.Wait(); err != nil {
	// 	return nil, err
	// }

	// Merge results for rule evaluation
	merged := &domain.BDCEmpresasResult{
		QueryId:              stage1Res.QueryId,
		BasicData:            stage1Res.BasicData,
		CurrentRelationships: stage1Res.CurrentRelationships,
		KycData:              kycRes.KycData,
		OwnersKyc:            ownersRes.OwnersKyc,
		EconomicGroupKyc:     econRes.EconomicGroupKyc,
	}

	analysis, err := domain.EvaluatePJSignals(merged, u.cnaeRepo)
	if err != nil {
		return nil, err
	}
	record := domain.ExtractPJRecord(merged)

	audit := domain.PJAuditTrail{
		BasicDataID:        stage1Res.QueryId,
		KycID:              kycRes.QueryId,
		OwnersKycID:        ownersRes.QueryId,
		EconomicGroupKycID: econRes.QueryId,
	}

	return &domain.PJVerificationResult{
		Analysis: analysis,
		Record:   record,
		Audit:    audit,
	}, nil
}
