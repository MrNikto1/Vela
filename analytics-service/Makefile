.PHONY: build run test lint migrate-up migrate-down

APP_NAME = analytics-service
CMD_DIR = ./cmd/server
BUILD_DIR = ./build

build:
	@echo "Building $(APP_NAME)..."
	go build -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)

run: build
	@echo "Running $(APP_NAME)..."
	./$(BUILD_DIR)/$(APP_NAME)

run-hot:
	@echo "Running $(APP_NAME) with hot reload..."
	go run $(CMD_DIR)/main.go

test:
	@echo "Running tests..."
	go test -v -race -count=1 ./...

lint:
	@echo "Running linter..."
	golangci-lint run ./...

migrate-up:
	@echo "Running migrations up..."
	migrate -path ./migrations -database "postgres://$${DB_USER}:$${DB_PASSWORD}@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" up

migrate-down:
	@echo "Running migrations down..."
	migrate -path ./migrations -database "postgres://$${DB_USER}:$${DB_PASSWORD}@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" down

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir ./migrations -seq $$name

deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
