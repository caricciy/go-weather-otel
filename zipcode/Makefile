# Variables
APP_NAME=zipcode-api
DOCKER_IMAGE=zipcode-api
DOCKER_TAG=latest

# Development
.PHONY: run
run:
	@go run cmd/main.go

.PHONY: build
build:
	@go build -o bin/$(APP_NAME) cmd/main.go

.PHONY: build-linux
build-linux:
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/$(APP_NAME)-linux cmd/main.go

# Testing
.PHONY: test
test:
	@go test -count=1 ./...

.PHONY: test-coverage
test-coverage:
	@go test -cover -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# Docker
.PHONY: docker-build
docker-build:
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

.PHONY: docker-run
docker-run:
	@docker run -p 8000:8000 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

# Cleanup
.PHONY: clean
clean:
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@go clean

# Dependencies
.PHONY: deps
deps:
	@go mod tidy
	@go mod download

# Help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  run              - Run application"
	@echo "  build            - Build binary"
	@echo "  test             - Run tests"
	@echo "  test-coverage    - Run tests with coverage"
	@echo "  docker-build     - Build Docker image"
	@echo "  docker-run       - Run Docker container"
	@echo "  clean            - Clean build artifacts"
	@echo "  deps             - Update dependencies"
