# Makefile
.PHONY: test run lint

test:
	go test ./... 

run:
	docker compose up -d --build

lint:
	golangci-lint run ./...