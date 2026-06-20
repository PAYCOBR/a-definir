package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // for scratch docker image

	_ "data-api/docs" // Swagger generated docs
	"data-api/internal/client"
	"data-api/internal/config"
	"data-api/internal/handler"
	"data-api/internal/infrastructure/repository"
	"data-api/internal/telemetry"
	"data-api/internal/usecase"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// @title PayCo Data API
// @version 1.0
// @description Core synchronous integration API for identity validation pipelines (Pessoa Física e Jurídica).
// @contact.name PayCo API Team
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT token.
func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load config", "error", err)
		os.Exit(1)
	}

	// 2. Setup Logging
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		level = slog.LevelInfo
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	ctx := context.Background()

	// 3. Setup OpenTelemetry
	otelShutdown, err := telemetry.InitOtelProvider(ctx, cfg.OtelExporterOtlpEndpoint)
	if err != nil {
		slog.Error("Failed to initialize OpenTelemetry", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := otelShutdown(context.Background()); err != nil {
			slog.Error("Error shutting down Otel provider", "error", err)
		}
	}()

	// 4. Initialize Clients
	s3Client := client.NewS3Client(cfg)
	bdcClient := client.NewBDCClient(cfg)

	// 5. Initialize Usecases
	verifyPFUsecase := usecase.NewVerifyPFUsecase(bdcClient, s3Client)
	verifyPFImageUsecase := usecase.NewVerifyPFImageUsecase(bdcClient, s3Client)
	cnaeRepo := repository.NewCNAEMemoryRepository()
	verifyPJUsecase := usecase.NewVerifyPJUsecase(bdcClient, cnaeRepo)

	// 6. Initialize Handlers and Middleware
	pfHandler := handler.NewVerifyPFHandler(verifyPFUsecase, cfg.ExternalCallTimeout)
	pfImageDocHandler := handler.NewVerifyPFImageHandler(verifyPFImageUsecase, false, cfg.ExternalCallTimeout)
	pfImageFaceHandler := handler.NewVerifyPFImageHandler(verifyPFImageUsecase, true, cfg.ExternalCallTimeout)
	pjHandler := handler.NewVerifyPJHandler(verifyPJUsecase, cfg.ExternalCallTimeout)
	omniauth := handler.NewOmniauthMiddleware(cfg)
	telemetryMw := handler.NewTelemetryMiddleware()

	// 7. Setup Router
	mux := http.NewServeMux()

	// Apply Middlewares: Omniauth wraps only the protected endpoints
	mux.Handle("/verify/pf", omniauth.Wrap(pfHandler))
	mux.Handle("/verify/pf/image/document", omniauth.Wrap(pfImageDocHandler))
	mux.Handle("/verify/pf/image/face", omniauth.Wrap(pfImageFaceHandler))
	mux.Handle("/verify/pj", omniauth.Wrap(pjHandler))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"up"}`))
	})

	// Swagger UI
	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	// Global Middleware wrap
	globalHandler := telemetryMw.Wrap(mux)

	// 8. Graceful Shutdown Setup
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: globalHandler,
	}
	go func() {
		slog.Info("Starting data-api service", "port", port, "log_config_level", cfg.LogLevel, "otel_enabled", cfg.OtelExporterOtlpEndpoint != "")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("Shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exited properly")
}
