package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"data-api/internal/client"
	"data-api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Erro ao carregar config: %v", err)
	}

	bdcClient := client.NewBDCClient(cfg)

	datasets := []string{"basic_data", "kyc", "owners_kyc", "economic_group_kyc"}
	cnpj := "33923798000100"

	fmt.Println("======================================")
	fmt.Printf("TESTANDO CLIENT BDC (Empresas) PARA CNPJ %s\n", cnpj)
	fmt.Println("======================================")

	res, err := bdcClient.Empresas(context.Background(), cnpj, datasets)
	if err != nil {
		log.Fatalf("Erro ao chamar Empresas: %v", err)
	}

	parsedJSON, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println("RESULTADO MAPEADO PELO CLIENTE BDC:")
	fmt.Println(string(parsedJSON))
	fmt.Println("======================================")
}
