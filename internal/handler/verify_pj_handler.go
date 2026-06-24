package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"data-api/internal/client"
	"data-api/internal/domain"
	"data-api/internal/telemetry"
	"data-api/internal/usecase"
)

type VerifyPJHandler struct {
	usecase *usecase.VerifyPJUsecase
	timeout time.Duration
}

func NewVerifyPJHandler(u *usecase.VerifyPJUsecase, timeout time.Duration) *VerifyPJHandler {
	return &VerifyPJHandler{usecase: u, timeout: timeout}
}

// ServeHTTP handles the PJ verification request.
// @Summary Verify Pessoa Jurídica (PJ)
// @Description Runs the PJ verification pipeline against BigDataCorp and returns risk signals.
// @Tags Pessoa Jurídica
// @Accept json
// @Produce json
// @Param request body domain.PJVerificationRequest true "CNPJ"
// @Security BearerAuth
// @Success 200 {object} domain.Envelope "Pipeline completed (verdict in message DA-0000, risk level in data.analysis)"
// @Failure 422 {object} domain.Envelope "Unprocessable Entity (invalid CNPJ or malformed request)"
// @Failure 500 {object} domain.Envelope "System Error during pipeline"
// @Router /verify/pj [post]
func (h *VerifyPJHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req domain.PJVerificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "DA-0002", "Malformed JSON request")
		return
	}

	doc := req.Document
	if doc == "" {
		writeError(w, http.StatusUnprocessableEntity, "DA-0002", "Missing document")
		return
	}

	doc = strings.ReplaceAll(doc, ".", "")
	doc = strings.ReplaceAll(doc, "-", "")
	doc = strings.ReplaceAll(doc, "/", "")

	if len(doc) != 14 {
		writeError(w, http.StatusUnprocessableEntity, "DA-0002", "Invalid CNPJ length")
		return
	}

	req.Document = doc

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	logger := telemetry.FromContext(ctx)
	logger.Info("Starting PJ verification pipeline", "document", doc)

	res, err := h.usecase.Execute(ctx, req)
	if err != nil {
		telemetry.RecordError(ctx, err)
		logger.Error("PJ Verification pipeline failed with system error", "error", err.Error())

		if errors.Is(err, domain.ErrMissingBasicData) {
			writeError(w, http.StatusBadGateway, "DA-0035", "Provider data missing")
			return
		}

		status := http.StatusInternalServerError
		code := "DA-0003"
		clientMsg := "Internal System Error"
		var upstreamErr *client.UpstreamError
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		} else if errors.As(err, &upstreamErr) {
			status = http.StatusBadGateway
			switch upstreamErr.ProviderCode {
			case -111, -401, -1000, -1200:
				code = "DA-0041"
				status = http.StatusInternalServerError
				clientMsg = "Provider Authentication Error"
			case -120:
				code = "DA-0042"
				status = http.StatusInternalServerError
				clientMsg = "Provider Configuration Error"
			case -320:
				code = "DA-0043"
				status = http.StatusInternalServerError
				clientMsg = "Provider Request Limit Reached"
			case -321, -1701:
				code = "DA-0044"
				status = http.StatusInternalServerError
				clientMsg = "Provider Invalid Request"
			}
		}

		writeError(w, status, code, clientMsg)
		return
	}

	logger.Info("PJ Verification pipeline completed", "risk_level", res.Analysis.RiskLevel)

	env := domain.Envelope{
		Status:  domain.EnvelopeStatusSuccess,
		Message: "[DA-0000] Analyzed",
		Data: domain.EnvelopeData{
			Analysis: &res.Analysis,
			Record:   &res.Record,
			Audit:    &res.Audit,
		},
	}

	if res.Analysis.RiskLevel == domain.RiskLevelCritical || res.Analysis.RiskLevel == domain.RiskLevelHigh {
		env.Status = domain.EnvelopeStatusError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(env)
}
