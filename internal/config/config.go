package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ExternalCallTimeout    time.Duration
	DocQualitySuccessCode  int
	FaceQualitySuccessCode int
	DocoscopySuccessCode   int
	FaceMatchSuccessCodes  []int
	BiometricCutoff        float64
	SanctionMatchRate      int
	// Observability & Graceful Shutdown
	LogLevel                 string
	ShutdownTimeout          time.Duration
	OtelExporterOtlpEndpoint string

	// App logic
	S3InternalBucket       string
	S3InternalRegion       string
	ImageDownloadSizeLimit int64 // in bytes
	ImageDownloadTimeout   time.Duration
	OmniauthToggle         bool
	OmniauthURL            string
	BDCAccessToken         string
	BDCTokenID             string
	BDCPlataformaURL       string
	BDCAppURL              string
	BDCPluginURL           string
}

func Load() (*Config, error) {
	_ = godotenv.Load() // silently load .env if it exists

	c := &Config{
		ExternalCallTimeout:    getEnvDuration("EXTERNAL_CALL_TIMEOUT", 10*time.Second),
		DocQualitySuccessCode:  getEnvInt("BDC_DOC_QUALITY_SUCCESS_CODE", 61),
		FaceQualitySuccessCode: getEnvInt("BDC_FACE_QUALITY_SUCCESS_CODE", 62),
		DocoscopySuccessCode:   getEnvInt("BDC_DOC_SUCCESS_CODE", 70),
		FaceMatchSuccessCodes:  getEnvIntSlice("BDC_FACE_MATCH_SUCCESS_CODES", []int{80, 81}),
		BiometricCutoff:        getEnvFloat("BIOMETRIC_SIMILARITY_CUTOFF", 90.00),
		SanctionMatchRate:      getEnvInt("SANCTION_MATCH_RATE", 95),
		S3InternalBucket:       getEnv("S3_INTERNAL_BUCKET", ""),
		S3InternalRegion:       getEnv("S3_INTERNAL_REGION", ""),
		ImageDownloadSizeLimit: getEnvInt64("IMAGE_DOWNLOAD_SIZE_LIMIT", 5*1024*1024), // default 5MB
		ImageDownloadTimeout:   getEnvDuration("IMAGE_DOWNLOAD_TIMEOUT", 5*time.Second),
		OmniauthToggle:         getEnvBool("OMNIAUTH_TOGGLE", false),
		OmniauthURL:            getEnv("OMNIAUTH_URL", ""),
		BDCAccessToken:         getEnv("BDC_ACCESS_TOKEN", ""),
		BDCTokenID:             getEnv("BDC_TOKEN_ID", ""),
		BDCPlataformaURL:       getEnv("BDC_PLATAFORMA_URL", "https://plataforma.bigdatacorp.com.br"),
		BDCAppURL:              getEnv("BDC_APP_URL", "https://app.bigdatacorp.com.br"),
		BDCPluginURL:           getEnv("BDC_PLUGIN_URL", "https://plugin.bigdatacorp.com.br"),
	}
	// Parse observability & shutdown
	c.LogLevel = strings.TrimSpace(os.Getenv("LOG_LEVEL"))
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	c.OtelExporterOtlpEndpoint = os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")

	if shutStr := os.Getenv("SHUTDOWN_TIMEOUT"); shutStr != "" {
		if dur, err := time.ParseDuration(shutStr); err == nil {
			c.ShutdownTimeout = dur
		} else {
			c.ShutdownTimeout = 15 * time.Second
		}
	} else {
		c.ShutdownTimeout = 15 * time.Second
	}

	return c, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvInt64(key string, defaultVal int64) int64 {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.ParseInt(val, 10, 64); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
	if val := strings.ToLower(os.Getenv(key)); val != "" {
		return val == "true" || val == "1"
	}
	return defaultVal
}

func getEnvIntSlice(key string, defaultVal []int) []int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	parts := strings.Split(val, ",")
	res := make([]int, 0, len(parts))
	for _, p := range parts {
		if i, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			res = append(res, i)
		}
	}
	return res
}
