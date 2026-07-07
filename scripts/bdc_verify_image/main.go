package main

import (
	"context"
	"encoding/json"
	"fmt"

	"data-api/internal/client"
	"data-api/internal/config"
)

func main() {
	cfg, _ := config.Load()
	bdcClient := client.NewBDCClient(cfg)

	// Create a minimal valid base64 1x1 pixel image
	pixelB64 := "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII="

	// Test 1: DOC_IMG and DOC_IMG_BACK
	res1, _ := bdcClient.Documentoscopy(context.Background(), "", pixelB64, pixelB64)
	out1, _ := json.Marshal(res1)
	fmt.Printf("Test 1 (DOC_IMG_BACK): %s\n", out1)
}
