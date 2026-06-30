.PHONY: help dev build run test lint fmt clean migrate generate proto

# === Variables ===
APP_NAME = chat-service
VERSION ?= $(shell git describe --tags 2>/dev/null || echo "dev")
BUILD_TIME = $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT = $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
GO ?= go
DOCKER ?= docker
DOCKER_COMPOSE ?= docker-compose

# === Paths ===
ROOT_DIR = $(shell dirname $(abspath $(lastword $(MAKEFILE_LIST))))
CMD_DIR = $(ROOT_DIR)/cmd/api
BUILD_DIR = $(ROOT_DIR)/build
BIN = $(BUILD_DIR)/$(APP_NAME)

# === Default target ===
help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*##' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*##"}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'
	@echo ""
	@echo "Environment variables:"
	@echo "  VERSION    - Version string (default: git tag)"
	@echo ""

# === Development ===
dev: generate ## Run service in development mode
	@echo "Starting $(APP_NAME) in development mode..."
	@$(GO) run $(CMD_DIR)/main.go

build: ## Build the binary
	@mkdir -p $(BUILD_DIR)
	$(GO) build -mod=mod \
		-ldflags="-s -w \
			-X 'main.Version=$(VERSION)' \
			-X 'main.BuildTime=$(BUILD_TIME)' \
			-X 'main.GitCommit=$(GIT_COMMIT)'" \
		-o $(BIN) \
		$(CMD_DIR)/main.go
	@echo "Built: $(BIN)"

run: build ## Run the built binary
	@$(BIN)

# === Testing ===
test: ## Run all tests
	$(GO) test -v -race -cover ./...

test-coverage: ## Run tests with coverage report
	$(GO) test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

short-test: ## Run short tests only
	$(GO) test -v -short ./...

# === Code Quality ===
lint: ## Run linter
	golangci-lint run --timeout 5m ./...

fmt: ## Format code
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

staticcheck: ## Run staticcheck
	staticcheck ./...

check: fmt vet lint ## Run all code quality checks

# === Code Generation ===
generate: proto ## Generate all code
	$(GO) generate ./...
	$(GO) mod tidy

proto: ## Generate protobuf files
	@which protoc >/dev/null 2>&1 || (echo "ERROR: protoc not found. Install protobuf-compiler." && exit 1)
	@which protoc-gen-go >/dev/null 2>&1 || go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@which protoc-gen-go-grpc >/dev/null 2>&1 || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	protoc --go_out=. --go-grpc_out=. \
		-I=. \
		internal/delivery/grpc/proto/chat.proto
	@echo "Protobuf files generated"

# === Database ===
migrate: ## Run database migrations
	@echo "Running migrations..."
	$(GO) run $(CMD_DIR)/migrate/main.go

migrate-create: ## Create new migration
	@which migrate >/dev/null 2>&1 || (echo "ERROR: migrate tool not found." && exit 1)
	migrate create -ext sql -dir migrations -seq $(name)

# === Docker ===
docker-build: ## Build Docker image
	$(DOCKER) build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .

docker-run: docker-build ## Run Docker container
	$(DOCKER) run -d \
		--name $(APP_NAME) \
		-p 8080:8080 \
		-p 8081:8081 \
		-p 9090:9090 \
		--env-file .env \
		$(APP_NAME):$(VERSION)

docker-stop: ## Stop Docker container
	$(DOCKER) stop $(APP_NAME) || true
	$(DOCKER) rm $(APP_NAME) || true

docker-compose-up: ## Start all services via docker-compose
	$(DOCKER_COMPOSE) up -d

docker-compose-down: ## Stop all services via docker-compose
	$(DOCKER_COMPOSE) down

# === Cleanup ===
clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	$(GO) clean

# === Git ===
commit: ## Create commit with message
	@git add -A
	@read -p "Commit message: " msg && git commit -m "$$msg"

tag: ## Create version tag
	@git tag -a $(VERSION) -m "Release $(VERSION)"
	@git push origin $(VERSION)

# === Install tools ===
tools: ## Install development tools
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest