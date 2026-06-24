package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"data-api/internal/client"
	"data-api/internal/domain"
	"data-api/internal/telemetry"
	"data-api/internal/usecase"
)

type VerifyPFHandler struct {
	usecase *usecase.VerifyPFUsecase
	timeout time.Duration
}

func NewVerifyPFHandler(u *usecase.VerifyPFUsecase, timeout time.Duration) *VerifyPFHandler {
	return &VerifyPFHandler{usecase: u, timeout: timeout}
}

// ServeHTTP handles the PF verification request.
// @Summary Verify Pessoa Física (PF)
// @Description Receives a document number and images (front, back, selfie) and orchestrates the BigDataCorp synchronous validation pipeline (Image Quality, Documentoscopy, Face Match, and KYC).
// @Tags Pessoa Física
// @Accept multipart/form-data
// @Produce json
// @Param document formData string true "CPF number (digits only or formatted)"
// @Param check_images formData bool false "When false, skips BDC image quality checks (stage 2) but NOT local pre-flight validation (stage 1). Images are still required. Default: true. See ADR 0032."
// @Param front_file formData file false "Front document image file. Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Param back_file formData file false "Back document image file. Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Param selfie_file formData file false "Selfie image file. Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Param front_url formData string false "URL to Front document image (alternative to file). Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Param back_url formData string false "URL to Back document image (alternative to file). Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Param selfie_url formData string false "URL to Selfie image (alternative to file). Allowed formats: jpg, jpeg, png, webp, gif. Max: 1024x1365/1.5MP/1.5MB"
// @Security BearerAuth
// @Success 200 {object} domain.Envelope "Validation evaluated. Overall status could be OK, REPROVED, etc."
// @Failure 422 {object} domain.Envelope "Unprocessable Entity (missing fields or bad parameters)"
// @Failure 500 {object} domain.Envelope "System Error during pipeline"
// @Router /verify/pf [post]
func (h *VerifyPFHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB max memory
		writeError(w, http.StatusUnprocessableEntity, "DA-0003", "System Error or Request too large")
		return
	}

	doc := r.FormValue("document")
	if doc == "" {
		writeError(w, http.StatusUnprocessableEntity, "DA-0002", "Missing document")
		return
	}
	// clean doc
	doc = strings.ReplaceAll(doc, ".", "")
	doc = strings.ReplaceAll(doc, "-", "")

	frontImg, err := parseImageSource(r, "front_file", "front_url")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "DA-0013", err.Error())
		return
	}
	backImg, err := parseImageSource(r, "back_file", "back_url")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "DA-0014", err.Error())
		return
	}
	selfieImg, err := parseImageSource(r, "selfie_file", "selfie_url")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "DA-0007", err.Error())
		return
	}

	checkImages := r.FormValue("check_images") != "false"

	req := domain.VerificationRequest{
		Document: doc,
		DocumentImages: domain.DocumentImages{
			Front: *frontImg,
			Back:  *backImg,
		},
		Selfie:      *selfieImg,
		CheckImages: checkImages,
	}

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	logger := telemetry.FromContext(ctx)
	logger.Info("Starting verification pipeline", "document", doc)

	res, err := h.usecase.Execute(ctx, req)
	if err != nil {
		telemetry.RecordError(ctx, err)
		logger.Error("Verification pipeline failed with system error", "error", err.Error())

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

	logger.Info("Verification pipeline completed", "overall_status", res.Overall)

	env := mapToEnvelope(res)

	// Determine HTTP status based on Envelope status (or specifics)
	// ADR 0016: 200 for Approved/Rejected, 422 for input error, 500 for system error.
	statusCode := http.StatusOK
	if env.Status == domain.EnvelopeStatusError {
		statusCode = http.StatusInternalServerError
	}
	// Note: You can add 422 logic if env.Message mapped to a validation code

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(env)
}

func parseImageSource(r *http.Request, fileKey, urlKey string) (*domain.ImageSource, error) {
	urlVal := r.FormValue(urlKey)
	if urlVal != "" {
		return &domain.ImageSource{
			Kind:  domain.KindS3URL,
			S3URL: urlVal,
		}, nil
	}

	file, _, err := r.FormFile(fileKey)
	if err != nil {
		if err == http.ErrMissingFile {
			return nil, io.ErrUnexpectedEOF // just a marker error
		}
		return nil, err
	}
	defer file.Close()

	bytes, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}

	return &domain.ImageSource{
		Kind:  domain.KindFile,
		Bytes: bytes,
	}, nil
}

func mapToEnvelope(res *domain.VerificationResult) domain.Envelope {
	env := domain.Envelope{
		Status:  domain.EnvelopeStatusSuccess,
		Message: "[DA-0001] Approved",
		Data: domain.EnvelopeData{
			Analysis: "DA-0001",
			Audit:    &res.Audit,
		},
	}

	if res.Overall == domain.StatusError {
		env.Status = domain.EnvelopeStatusError
		env.Message = "[DA-0003] System Error"
		env.Data.Analysis = "DA-0003"
		return env
	}

	if res.Overall != domain.StatusOK {
		env.Status = domain.EnvelopeStatusError
		env.Message = "[DA-0002] Rejected"
		env.Data.Analysis = "DA-0002"

		if res.Compliance.Status == domain.StatusFailed {
			env.Message = "[DA-0017] Political exposure detected"
			env.Data.Analysis = "DA-0017"
		} else if res.Overall == domain.StatusValidationError && len(res.Identity.ForensicMessages) > 0 {
			env.Message = "[DA-0045] Local image validation failed"
			env.Data.Analysis = "DA-0045"
		} else if res.Identity.DocumentStatus == domain.StatusValidationError {
			env.Message = "[DA-0012] Document image validation did not pass"
			env.Data.Analysis = "DA-0012"
		}
	}

	// Forensic messages → data.analysis_result (top-level, not inside record)
	if res.Overall == domain.StatusValidationError && len(res.Identity.ForensicMessages) > 0 {
		for _, msg := range res.Identity.ForensicMessages {
			env.Data.AnalysisResult = append(env.Data.AnalysisResult, domain.AnalysisResult{
				Description: msg,
			})
		}
	}

	// Always map the extracted personal data (populated whenever documentoscopy ran)
	record := &domain.Record{
		CPF:        res.Identity.Extracted.CPF,
		RG:         res.Identity.Extracted.RG,
		Name:       res.Identity.Extracted.Name,
		BirthDate:  res.Identity.Extracted.BirthDate,
		MotherName: res.Identity.Extracted.MothersName,
		Age:        res.Identity.Extracted.Age,
	}
	if record.CPF != "" || record.RG != "" || record.Name != "" || record.BirthDate != "" || record.MotherName != "" || record.Age != 0 {
		env.Data.Record = record
	}

	doc := &domain.Document{
		DocumentType:   res.Identity.DocumentExtracted.DocumentType,
		DocumentNumber: res.Identity.DocumentExtracted.DocumentNumber,
		ExpeditionDate: res.Identity.DocumentExtracted.ExpeditionDate,
		UF:             res.Identity.DocumentExtracted.UF,
		EmissionLocale: res.Identity.DocumentExtracted.EmissionLocale,
		EmissionPlace:  res.Identity.DocumentExtracted.EmissionPlace,
		ValidDate:      res.Identity.DocumentExtracted.ValidDate,
	}
	// We only include the document if it has some values, but since it's pointers and omitempty
	// we will always assign it and let json.Marshal handle empty strings,
	// or we can check if it's empty to avoid `{}`.
	if doc.DocumentType != "" || doc.DocumentNumber != "" {
		env.Data.Document = doc
	}

	return env
}
