.PHONY: swagger test build run lint setup-hooks

swagger:
	swag init -g cmd/server/main.go -o ./docs

test:
	go test ./... -v

build:
	go build -o bin/server cmd/server/main.go

run:
	go run cmd/server/main.go

lint:
	go fmt ./...
	go vet ./...

setup-hooks:
	mkdir -p .git/hooks
	cp scripts/pre-commit.sh .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit
