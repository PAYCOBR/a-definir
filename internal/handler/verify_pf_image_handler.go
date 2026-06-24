package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"data-api/internal/client"
	"data-api/internal/domain"
	"data-api/internal/telemetry"
	"data-api/internal/usecase"
)

type VerifyPFImageHandler struct {
	usecase *usecase.VerifyPFImageUsecase
	isFace  bool
	timeout time.Duration
}

func NewVerifyPFImageHandler(u *usecase.VerifyPFImageUsecase, isFace bool, timeout time.Duration) *VerifyPFImageHandler {
	return &VerifyPFImageHandler{
		usecase: u,
		isFace:  isFace,
		timeout: timeout,
	}
}

// ServeHTTP handles the standalone PF image validation request.
// @Summary Standalone Image Validation
// @Description Validates a single image (document or face) against BigDataCorp Image Quality endpoint without running the full KYC/Biometrics pipeline.
// @Tags Pessoa Física
// @Accept multipart/form-data
// @Produce json
// @Param image_file formData file false "Image file to validate. Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Param image_url formData string false "URL to Image (alternative to file). Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Security BearerAuth
// @Success 200 {object} domain.ImageValidationEnvelope "Validation evaluated."
// @Failure 422 {object} domain.Envelope "Unprocessable Entity (missing fields or bad parameters)"
// @Failure 500 {object} domain.Envelope "System Error during pipeline"
// @Failure 502 {object} domain.Envelope "Upstream API Error"
// @Failure 504 {object} domain.Envelope "Upstream API Timeout"
// @Router /verify/pf/image/document [post]
// @Router /verify/pf/image/face [post]
func (h *VerifyPFImageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max memory
		writeError(w, http.StatusUnprocessableEntity, "DA-0003", "System Error or Request too large")
		return
	}

	img, err := parseImageSource(r, "image_file", "image_url")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "DA-0003", "Missing image_file or image_url")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	logger := telemetry.FromContext(ctx)
	logger.Info("Starting standalone image validation")

	data, err := h.usecase.Execute(ctx, *img, h.isFace)
	if err != nil {
		telemetry.RecordError(ctx, err)
		logger.Error("Image validation failed", "error", err.Error())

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

	env := domain.ImageValidationEnvelope{
		Status:  domain.EnvelopeStatusSuccess,
		Message: "[DA-0000] Analyzed",
		Data:    *data,
	}

	if data.Result == "rejected" {
		env.Status = domain.EnvelopeStatusError
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(env)
}
