package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"data-api/internal/config"
	"data-api/internal/domain"
	"data-api/internal/telemetry"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type BDCClient struct {
	cfg        *config.Config
	httpClient *http.Client
}

type UpstreamError struct {
	Provider        string
	StatusCode      int
	ProviderCode    int
	ProviderMessage string
}

func (e *UpstreamError) Error() string {
	if e.ProviderCode != 0 {
		return fmt.Sprintf("%s HTTP error: %d (Code: %d, Message: %s)", e.Provider, e.StatusCode, e.ProviderCode, e.ProviderMessage)
	}
	return fmt.Sprintf("%s HTTP error: %d", e.Provider, e.StatusCode)
}

func NewBDCClient(cfg *config.Config) *BDCClient {
	return &BDCClient{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout:   cfg.ExternalCallTimeout,
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}
}

func (c *BDCClient) doRequest(ctx context.Context, method, url string, body any) ([]byte, error) {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	if c.cfg.BDCAccessToken != "" {
		req.Header.Set("AccessToken", c.cfg.BDCAccessToken)
	}
	if c.cfg.BDCTokenID != "" {
		req.Header.Set("TokenId", c.cfg.BDCTokenID)
	}

	reqID := telemetry.RequestIDFromContext(ctx)
	if reqID != "" {
		req.Header.Set("X-Correlation-Id", reqID) // or X-Request-Id depending on provider
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	resBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var providerCode int
	var providerMsg string

	var bdcErr struct {
		Code    int    `json:"Code"`
		Message string `json:"Message"`
		Status  map[string][]struct {
			Code    int    `json:"Code"`
			Message string `json:"Message"`
		} `json:"Status"`
	}

	if err := json.Unmarshal(resBytes, &bdcErr); err == nil {
		if bdcErr.Code < 0 {
			providerCode = bdcErr.Code
			providerMsg = bdcErr.Message
		} else {
			for _, statuses := range bdcErr.Status {
				if len(statuses) > 0 && statuses[0].Code < 0 {
					providerCode = statuses[0].Code
					providerMsg = statuses[0].Message
					break
				}
			}
		}
	}

	if resp.StatusCode >= 400 || providerCode < 0 {
		upstreamErr := &UpstreamError{
			Provider:        "BDC",
			StatusCode:      resp.StatusCode,
			ProviderCode:    providerCode,
			ProviderMessage: providerMsg,
		}

		return nil, upstreamErr
	}

	return resBytes, nil
}

// ImageQuality
type bdcImageQualityResponse struct {
	TicketID       string `json:"ticketId"`
	ResultCode     int    `json:"resultCode"`
	ResultMessage  string `json:"resultMessage"`
	ImageIsBig     bool   `json:"imageIsBig"`
	OverSizedImage bool   `json:"overSizedImage"`
	DownSizedImage bool   `json:"downSizedImage"`
	PoorImage      bool   `json:"poorImage"`
	ContainsFace   bool   `json:"containsFace"`
	// Deprecated: BDC returns false positives for this field. No longer used for validation.
	ImageDistanceOk    bool     `json:"imageDistanceOk"`
	ValidationFeedback []string `json:"validation_Feedback"`
}

func (c *BDCClient) ImageQuality(ctx context.Context, isFace bool, base64 string) (*domain.ImageQualityResult, string, error) {
	url := c.cfg.BDCPluginURL + "/qualidadedeimagem/documento"
	expectedCode := c.cfg.DocQualitySuccessCode
	if isFace {
		url = c.cfg.BDCPluginURL + "/qualidadedeimagem/face"
		expectedCode = c.cfg.FaceQualitySuccessCode
	}

	payload := map[string]string{"image": base64}
	resBytes, err := c.doRequest(ctx, http.MethodPost, url, payload)
	if err != nil {
		return nil, "", err
	}

	var raw bdcImageQualityResponse
	if err := json.Unmarshal(resBytes, &raw); err != nil {
		return nil, "", err
	}

	status := domain.StatusOK
	if raw.ResultCode != expectedCode {
		status = domain.StatusValidationError // or ERROR depending on rules, but caller maps DA-codes
	}

	return &domain.ImageQualityResult{
		ImageIsBig:      raw.ImageIsBig,
		OverSizedImage:  raw.OverSizedImage,
		DownSizedImage:  raw.DownSizedImage,
		PoorImage:       raw.PoorImage,
		ContainsFace:    raw.ContainsFace,
		ImageDistanceOk: raw.ImageDistanceOk,
		ResultCode:      raw.ResultCode,
		Status:          status,
		Feedback:        raw.ValidationFeedback,
	}, raw.TicketID, nil
}

type BDCOfficialInfo struct {
	OfficialName       string `json:"OFFICIALNAME"`
	OfficialBirthDate  string `json:"OFFICIALBIRTHDATE"`
	OfficialMotherName string `json:"OFFICIALMOTHERNAME"`
	OfficialAge        string `json:"OFFICIALAGE"`
}

type BDCDocInfo struct {
	DocType              any    `json:"DOCTYPE"`
	Name                 string `json:"NAME"`
	CPF                  string `json:"CPF"`
	BirthDate            string `json:"BIRTHDATE"`
	MotherName           string `json:"MOTHERNAME"`
	IdentificationNumber string `json:"IDENTIFICATIONNUMBER"`
	ExpeditionDate       string `json:"EXPEDITIONDATE"`
	IdentificationUF     string `json:"IDENTIFICATIONUF"`
	DocEmissionPlace     string `json:"DOCEMISSIONPLACE"`
	PlaceOfEmission      string `json:"PLACEOFEMISSION"`
	ValidDate            string `json:"VALIDDATE"`
}

type bdcDocoscopyResponse struct {
	TicketID            string          `json:"TicketId"`
	ResultCode          int             `json:"ResultCode"`
	ResultMessage       string          `json:"ResultMessage"`
	OfficialInfo        BDCOfficialInfo `json:"OfficialInfo"`
	ForensicValidations map[string]any  `json:"ForensicValidations"` // Keys are validation codes (e.g. "-924")
	DocInfo             BDCDocInfo      `json:"DocInfo"`
}

type bdcDocoscopyRequest struct {
	Parameters          []string `json:"Parameters"`
	ForensicValidations bool     `json:"ForensicValidations"`
	SearchFace          bool     `json:"SearchFace"`
}

func (c *BDCClient) Documentoscopy(ctx context.Context, cpf string, frontBase64, backBase64 string) (*domain.DocoscopyResult, error) {
	url := c.cfg.BDCAppURL + "/bigid/documentoscopia/checar"

	params := []string{"DOC_IMG=" + frontBase64}
	if backBase64 != "" {
		params = append(params, "DOC_IMG_BACK="+backBase64)
	}
	// TODO: Consider adding CPF back if needed for background check fallbacks
	// if cpf != "" {
	// 	params = append(params, "CPF="+cpf)
	// }

	payload := bdcDocoscopyRequest{
		Parameters:          params,
		ForensicValidations: true,
		SearchFace:          true,
	}

	reqBytes, _ := json.MarshalIndent(payload, "", "  ")
	_ = os.WriteFile("bdc_raw_docoscopy_req.json", reqBytes, 0644)

	resBytes, err := c.doRequest(ctx, http.MethodPost, url, payload)
	if err != nil {
		return nil, err
	}

	if len(resBytes) == 0 {
		return nil, fmt.Errorf("empty JSON response from BigDataCorp Documentoscopy")
	}

	_ = os.WriteFile("bdc_raw_docoscopy_res.json", resBytes, 0644)

	var raw bdcDocoscopyResponse
	if err := json.Unmarshal(resBytes, &raw); err != nil {
		return nil, err
	}

	docTypeStr := ""
	docNumStr := raw.DocInfo.IdentificationNumber
	extName := raw.DocInfo.Name
	extBirth := raw.DocInfo.BirthDate
	extMother := raw.DocInfo.MotherName
	extCPF := raw.DocInfo.CPF
	extRG := raw.DocInfo.IdentificationNumber

	if docMap, ok := raw.DocInfo.DocType.(map[string]any); ok {
		if t, ok := docMap["TYPE"].(string); ok {
			docTypeStr = t
		}
		if num, ok := docMap["CNHNUMBER"].(string); ok && num != "" {
			docNumStr = num
		} else if num, ok := docMap["IDENTIFICATIONNUMBER"].(string); ok && num != "" {
			docNumStr = num
			if extRG == "" {
				extRG = num
			}
		}
		// Fallbacks with ALL CAPS keys
		if n, ok := docMap["NAME"].(string); ok && n != "" && extName == "" {
			extName = n
		}
		if b, ok := docMap["BIRTHDATE"].(string); ok && b != "" && extBirth == "" {
			extBirth = b
		}
		if m, ok := docMap["MOTHERNAME"].(string); ok && m != "" && extMother == "" {
			extMother = m
		}
		if c, ok := docMap["CPF"].(string); ok && c != "" && extCPF == "" {
			extCPF = c
		}
		// Fallbacks with PascalCase keys just in case
		if n, ok := docMap["Name"].(string); ok && n != "" && extName == "" {
			extName = n
		}
		if b, ok := docMap["BirthDate"].(string); ok && b != "" && extBirth == "" {
			extBirth = b
		}
		if m, ok := docMap["MotherName"].(string); ok && m != "" && extMother == "" {
			extMother = m
		}
		if c, ok := docMap["Cpf"].(string); ok && c != "" && extCPF == "" {
			extCPF = c
		}
	} else if t, ok := raw.DocInfo.DocType.(string); ok {
		docTypeStr = t
	}

	// Ultimate fallback to OfficialInfo (government data)
	if extName == "" && raw.OfficialInfo.OfficialName != "" {
		extName = raw.OfficialInfo.OfficialName
	}
	if extBirth == "" && raw.OfficialInfo.OfficialBirthDate != "" {
		extBirth = raw.OfficialInfo.OfficialBirthDate
	}
	if extMother == "" && raw.OfficialInfo.OfficialMotherName != "" {
		extMother = raw.OfficialInfo.OfficialMotherName
	}

	extracted := domain.ExtractedRecord{
		Name:        extName,
		BirthDate:   extBirth,
		MothersName: extMother,
		CPF:         extCPF,
		RG:          extRG,
	}
	if raw.OfficialInfo.OfficialAge != "" {
		if age, err := strconv.Atoi(raw.OfficialInfo.OfficialAge); err == nil {
			extracted.Age = age
		} else {
			telemetry.FromContext(ctx).Warn("Failed to parse OfficialAge", "age_str", raw.OfficialInfo.OfficialAge, "error", err.Error())
		}
	}

	docExtracted := domain.ExtractedDocument{
		DocumentType:   docTypeStr,
		DocumentNumber: docNumStr,
		ExpeditionDate: raw.DocInfo.ExpeditionDate,
		UF:             raw.DocInfo.IdentificationUF,
		EmissionLocale: raw.DocInfo.DocEmissionPlace,
		EmissionPlace:  raw.DocInfo.PlaceOfEmission,
		ValidDate:      raw.DocInfo.ValidDate,
	}

	return &domain.DocoscopyResult{
		TicketID:            raw.TicketID,
		Extracted:           extracted,
		DocumentExtracted:   docExtracted,
		ForensicValidations: raw.ForensicValidations,
	}, nil
}

// FaceMatch
type bdcFaceMatchResponse struct {
	TicketID      string `json:"TicketId"`
	ResultCode    int    `json:"ResultCode"`
	ResultMessage string `json:"ResultMessage"`
	EstimatedInfo struct {
		Similarity any `json:"Similarity"`
	} `json:"EstimatedInfo"`
}

type bdcFaceMatchRequest struct {
	Parameters []string `json:"Parameters"`
}

func (c *BDCClient) FaceMatch(ctx context.Context, baseBase64, matchBase64 string) (*domain.BiometricResult, string, error) {
	url := c.cfg.BDCAppURL + "/bigid/biometrias/facematch"
	payload := bdcFaceMatchRequest{
		Parameters: []string{
			"BASE_FACE_IMG=" + baseBase64,
			"MATCH_IMG=" + matchBase64,
		},
	}

	resBytes, err := c.doRequest(ctx, http.MethodPost, url, payload)
	if err != nil {
		return nil, "", err
	}

	if len(resBytes) == 0 {
		return nil, "", fmt.Errorf("empty JSON response from BigDataCorp FaceMatch")
	}

	var single bdcFaceMatchResponse
	var slice []bdcFaceMatchResponse

	var first *bdcFaceMatchResponse
	if err := json.Unmarshal(resBytes, &single); err == nil {
		first = &single
	} else if err := json.Unmarshal(resBytes, &slice); err == nil && len(slice) > 0 {
		first = &slice[0]
	} else {
		return nil, "", fmt.Errorf("could not parse FaceMatch response: %v (body: %s)", err, string(resBytes))
	}

	isMatchCode := false
	for _, cde := range c.cfg.FaceMatchSuccessCodes {
		if first.ResultCode == cde {
			isMatchCode = true
			break
		}
	}

	similarityVal := 0.0
	if first.EstimatedInfo.Similarity != nil {
		switch v := first.EstimatedInfo.Similarity.(type) {
		case string:
			fmt.Sscanf(v, "%f", &similarityVal)
		case float64:
			similarityVal = v
		}
	}

	isMatch := isMatchCode && similarityVal >= c.cfg.BiometricCutoff
	status := domain.StatusOK
	if !isMatch {
		status = domain.StatusRefused
	}

	return &domain.BiometricResult{
		Similarity:    similarityVal,
		Match:         isMatch,
		Status:        status,
		ResultMessage: first.ResultMessage,
	}, first.TicketID, nil
}

// KYC (Pessoas)
type bdcKycResponse struct {
	QueryId string `json:"QueryId"` // KYC uses QueryId, but is it QueryId or queryId? 'rules.md' says QueryId
	Status  map[string][]struct {
		Code    int    `json:"Code"`
		Message string `json:"Message"`
	} `json:"Status"`
	Evidences map[string][]struct {
		Id string `json:"Id"`
	} `json:"Evidences"`
	Result []map[string]any `json:"Result"`
}

type bdcKycRequest struct {
	Datasets string `json:"Datasets"`
	Q        string `json:"q"`
}

func (c *BDCClient) KYC(ctx context.Context, document string, datasets []string) (*domain.KYCResult, error) {
	url := c.cfg.BDCPlataformaURL + "/pessoas"
	payload := bdcKycRequest{
		Datasets: strings.Join(datasets, ","),
		Q:        "doc{" + document + "}",
	}

	resBytes, err := c.doRequest(ctx, http.MethodPost, url, payload)
	if err != nil {
		return nil, err
	}

	var raw bdcKycResponse
	if err := json.Unmarshal(resBytes, &raw); err != nil {
		return nil, err
	}

	isPep := false
	for _, kycData := range raw.Result {
		if val, ok := kycData["IsPep"].(bool); ok && val {
			isPep = true
		}
		if val, ok := kycData["WasFormerlyElected"].(bool); ok && val {
			isPep = true
		}
	}

	return &domain.KYCResult{
		QueryID: raw.QueryId,
		IsPep:   isPep,
	}, nil
}

// Empresas (PJ)
type bdcEmpresasResponse struct {
	QueryId string `json:"QueryId"`
	Result  []struct {
		BasicData            *domain.EmpresasBasicData     `json:"BasicData"`
		CurrentRelationships []domain.EmpresasRelationship `json:"CurrentRelationships"`
		KycData              *domain.EmpresasKycData       `json:"KycData"`
		OwnersKyc            map[string]any                `json:"OwnersKycData"`
		EconomicGroupKycData *domain.EconomicGroupKycData  `json:"EconomicGroupKycData"`
	} `json:"Result"`
	Status map[string][]struct {
		Code    int    `json:"Code"`
		Message string `json:"Message"`
	} `json:"Status"`
}

type bdcEmpresasRequest struct {
	Datasets string `json:"Datasets"`
	Q        string `json:"q"`
}

func (c *BDCClient) Empresas(ctx context.Context, document string, datasets []string) (*domain.BDCEmpresasResult, error) {
	url := c.cfg.BDCPlataformaURL + "/empresas"
	payload := bdcEmpresasRequest{
		Datasets: strings.Join(datasets, ","),
		Q:        "doc{" + document + "}",
	}

	resBytes, err := c.doRequest(ctx, http.MethodPost, url, payload)
	if err != nil {
		return nil, err
	}

	var raw bdcEmpresasResponse
	if err := json.Unmarshal(resBytes, &raw); err != nil {
		return nil, err
	}

	for _, ds := range datasets {
		if statusList, ok := raw.Status[ds]; ok {
			for _, st := range statusList {
				if st.Code != 0 {
					return nil, fmt.Errorf("BDC dataset %s error: code %d - %s", ds, st.Code, st.Message)
				}
			}
		}
	}

	var result domain.BDCEmpresasResult
	result.QueryId = raw.QueryId

	if len(raw.Result) > 0 {
		res := raw.Result[0]
		result.BasicData = res.BasicData
		result.CurrentRelationships = res.CurrentRelationships
		result.KycData = res.KycData
		result.EconomicGroupKyc = res.EconomicGroupKycData

		if res.OwnersKyc != nil {
			owners := &domain.EmpresasOwnersKyc{
				CompanyOwnersKycData: make(map[string]domain.EmpresasKycData),
				PeopleOwnersKycData:  make(map[string]domain.EmpresasKycData),
			}
			for k, v := range res.OwnersKyc {
				switch k {
				case "ActiveOwners":
					if list, ok := v.([]any); ok {
						for _, item := range list {
							if str, ok := item.(string); ok {
								owners.ActiveOwners = append(owners.ActiveOwners, str)
							}
						}
					}
				case "CompanyOwnersKycData":
					if companyMap, ok := v.(map[string]any); ok {
						for doc, data := range companyMap {
							bytes, _ := json.Marshal(data)
							var kycData domain.EmpresasKycData
							if err := json.Unmarshal(bytes, &kycData); err == nil {
								owners.CompanyOwnersKycData[doc] = kycData
							}
						}
					}
				case "PeopleOwnersKycData":
					if peopleMap, ok := v.(map[string]any); ok {
						for doc, data := range peopleMap {
							bytes, _ := json.Marshal(data)
							var kycData domain.EmpresasKycData
							if err := json.Unmarshal(bytes, &kycData); err == nil {
								owners.PeopleOwnersKycData[doc] = kycData
							}
						}
					}
				}
			}
			result.OwnersKyc = owners
		}
	}

	return &result, nil
}
