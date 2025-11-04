# Caddy Request Deadline Module
# Makefile for building, testing, and development

.PHONY: help build test test-coverage test-integration benchmark clean deps lint fmt vet \
        xcaddy-build example-start example-stop example-restart example-validate \
        release-check version env

# Default target
help: ## Show this help message
	@echo "Caddy Request Deadline Module"
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Build variables
MODULE_NAME := github.com/chalabi2/caddy-request-deadline
BINARY_NAME := caddy-request-deadline
COVERAGE_FILE := coverage.txt

# Build targets
build: ## Build the Go module
	@echo "Building Go module..."
	go build -v ./...

test: ## Run unit tests
	@echo "Running unit tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -race -coverprofile=$(COVERAGE_FILE) -covermode=atomic -v ./...
	go tool cover -html=$(COVERAGE_FILE) -o coverage.html
	@echo "Coverage report: coverage.html"

test-integration: ## Run integration tests (requires free ports 28081, 28082)
	@echo "Running integration tests..."
	go test -tags=integration -v ./...

benchmark: ## Run performance benchmarks
	@echo "Running benchmarks..."
	go test -bench=. -benchmem -run=^$ ./... | tee benchmark-results.txt || true

# Code quality targets
lint: ## Run golangci-lint
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint not found. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run ./...; \
	fi

fmt: ## Format Go code
	@echo "Formatting code..."
	go fmt ./...
	@if command -v goimports >/dev/null 2>&1; then \
		goimports -w .; \
	else \
		echo "goimports not found. Installing..."; \
		go install golang.org/x/tools/cmd/goimports@latest; \
		goimports -w .; \
	fi

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

# Dependencies
deps: ## Install/update dependencies
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	go mod verify

# xcaddy targets
xcaddy-build: ## Build Caddy with this plugin using xcaddy
	@echo "Building Caddy with request-deadline plugin..."
	@if command -v xcaddy >/dev/null 2>&1; then \
		xcaddy build --with $(MODULE_NAME)=.; \
	else \
		echo "xcaddy not found. Installing..."; \
		go install github.com/caddyserver/xcaddy/cmd/xcaddy@latest; \
		xcaddy build --with $(MODULE_NAME)=.; \
	fi

# Examples
example-start: xcaddy-build ## Start example configuration
	@echo "Starting example Caddy configuration..."
	@if [ -f ./caddy ]; then \
		./caddy run --config examples/Caddyfile --adapter caddyfile; \
	else \
		echo "Caddy binary not found. Run 'make xcaddy-build' first."; \
	fi

example-stop: ## Stop running Caddy instance
	@echo "Stopping Caddy..."
	@pkill -f "caddy run" || echo "No Caddy process found"

example-restart: example-stop example-start ## Restart example configuration

example-validate: xcaddy-build ## Validate example configuration
	@echo "Validating example configurations..."
	./caddy validate --config examples/Caddyfile --adapter caddyfile
	./caddy validate --config examples/config.json

# Release helpers
release-check: test-coverage lint vet ## Run checks before release
	@echo "Pre-release checks complete."

version: ## Show environment info
	@echo "Module: $(MODULE_NAME)"
	@echo "Go: $$(go version)"
	@echo "Tag: $$(git describe --tags --always --dirty 2>/dev/null || echo dev)"

# Cleanup
clean: ## Clean build artifacts and cache
	@echo "Cleaning..."
	go clean -cache -testcache -modcache
	rm -f caddy $(COVERAGE_FILE) coverage.html benchmark-results.txt

env: ## Show development environment information
	@echo "Go: $$(go version)"
	@echo "GOPATH: $$(go env GOPATH)"
	@echo "GOOS: $$(go env GOOS)"
	@echo "GOARCH: $$(go env GOARCH)"
	@command -v xcaddy >/dev/null 2>&1 && echo "✅ xcaddy" || echo "❌ xcaddy (run 'go install github.com/caddyserver/xcaddy/cmd/xcaddy@latest')"
	@command -v golangci-lint >/dev/null 2>&1 && echo "✅ golangci-lint" || echo "❌ golangci-lint (run 'go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest')"


