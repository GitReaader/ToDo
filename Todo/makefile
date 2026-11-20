# Makefile
.PHONY: test api-run db-run lint

test:
	go test ./... 

api-run:
	go run ./cmd/api/main.go

db-run:
	go run ./cmd/db_service/main.go

lint:
	golangci-lint run ./...