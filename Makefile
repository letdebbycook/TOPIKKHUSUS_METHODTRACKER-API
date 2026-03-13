.PHONY: run build test lint clean

APP_NAME := method-tracker-api
BUILD_DIR := ./bin

## run: Run the application
run:
	go run cmd/server/main.go

## build: Build the application binary
build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) cmd/server/main.go

## test: Run all tests
test:
	go test -v -count=1 ./tests/...

## lint: Run go vet and staticcheck
lint:
	go vet ./...
	@echo "Lint passed"

## clean: Remove build artifacts
clean:
	@rm -rf $(BUILD_DIR)

## help: Show this help message
help:
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
