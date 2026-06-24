package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"

	"data-api/internal/client"
	"data-api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erro config: %v", err)
	}
	bdcClient := client.NewBDCClient(cfg)

	imgBytes, err := os.ReadFile(".tmp/foto.png")
	if err != nil {
		log.Fatalf("Erro reading image: %v", err)
	}

	base64Str := base64.StdEncoding.EncodeToString(imgBytes)

	// Add the same data payload printing block as in bigdatacorp client
	url := cfg.BDCPluginURL + "/qualidadedeimagem/documento"
	fmt.Printf("Testing ImageQuality at %s...\n", url)
	
	// We will call the client directly which prints raw json if we edit it
	res, ticket, err := bdcClient.ImageQuality(context.Background(), false, base64Str)
	if err != nil {
		log.Fatalf("Erro calling ImageQuality: %v", err)
	}
	fmt.Printf("Success! Ticket: %s\n", ticket)
	fmt.Printf("Result: %+v\n", res)
}
