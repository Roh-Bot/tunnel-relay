.PHONY: build run deps


build: ## Build the application
	@echo "Building the application"
	@echo "Current directory: $(CURDIR)"
	@echo $(wildcard ./internal/config/*)
	@echo "Make sure to change copy/exe command for LINUX/OSX"
	go build -ldflags="-s -w" -tags 'netgo' -o bin/tunnel-relay.exe cmd/tunnel-relay/main.go
	copy .\internal\config\config.yaml .\bin
	@echo "Build successful"

run: ## Run the application
	go run --race cmd/tunnel-relay/main.go

deps: ## Download dependencies
	go mod download
	go mod tidy

.DEFAULT_GOAL := help