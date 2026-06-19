package main

import (
	"log"
	"net/http"
	"os"

	"data-api/internal/client"
	"data-api/internal/config"
	"data-api/internal/handler"
	"data-api/internal/usecase"
)

func main() {
	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Initialize Clients
	s3Client := client.NewS3Client(cfg)
	bdcClient := client.NewBDCClient(cfg)

	// 3. Initialize Usecases
	verifyPFUsecase := usecase.NewVerifyPFUsecase(bdcClient, s3Client)

	// 4. Initialize Handlers and Middleware
	pfHandler := handler.NewVerifyPFHandler(verifyPFUsecase, cfg.ExternalCallTimeout)
	omniauth := handler.NewOmniauthMiddleware(cfg)

	// 5. Setup Router
	mux := http.NewServeMux()

	// Endpoints
	mux.Handle("/verify/pf", omniauth.Wrap(pfHandler))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"up"}`))
	})

	// 6. Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Starting data-api service on port %s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
