.PHONY: swagger test build run

swagger:
	swag init -g cmd/server/main.go -o ./docs

test:
	go test ./... -v

build:
	go build -o bin/server cmd/server/main.go

run:
	go run cmd/server/main.go
