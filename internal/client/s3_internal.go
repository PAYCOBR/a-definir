package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"data-api/internal/config"
	"data-api/internal/domain"
	"data-api/internal/telemetry"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type S3Client struct {
	cfg        *config.Config
	httpClient *http.Client
}

func NewS3Client(cfg *config.Config) *S3Client {
	return &S3Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout:   cfg.ImageDownloadTimeout,
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}
}

// FetchImage downloads the image from S3, applying size limits and validating the bucket
func (c *S3Client) FetchImage(ctx context.Context, u string) (*domain.ImageSource, error) {
	// Simple validation to ensure URL belongs to internal bucket (ADR 0006)
	if c.cfg.S3InternalBucket != "" && !strings.Contains(u, c.cfg.S3InternalBucket) {
		return nil, fmt.Errorf("URL does not point to internal bucket: %s", u)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}

	reqID := telemetry.RequestIDFromContext(ctx)
	if reqID != "" {
		req.Header.Set("X-Request-Id", reqID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch S3 image: status %d", resp.StatusCode)
	}

	// Read with limit (ADR 0006)
	limitedReader := io.LimitReader(resp.Body, c.cfg.ImageDownloadSizeLimit+1)
	bytes, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, err
	}

	if int64(len(bytes)) > c.cfg.ImageDownloadSizeLimit {
		return nil, fmt.Errorf("image exceeds maximum size limit of %d bytes", c.cfg.ImageDownloadSizeLimit)
	}

	return &domain.ImageSource{
		Kind:  domain.KindS3URL,
		S3URL: u,
		Bytes: bytes, // we populate bytes for downstream base64 encoding
	}, nil
}
