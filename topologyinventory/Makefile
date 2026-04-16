SHELL := /bin/sh

.DEFAULT_GOAL := help

MODULE := topologyinventory
APP := app
BIN_DIR := bin
BIN := $(BIN_DIR)/$(APP)
CMD_PATH := ./cmd/networkcli
GCI_TOOL := github.com/daixiang0/gci
GOFUMPT_TOOL := mvdan.cc/gofumpt
GOLINES_TOOL := github.com/segmentio/golines
GOLANGCI_LINT_TOOL := github.com/golangci/golangci-lint/v2/cmd/golangci-lint

.PHONY: help install dev fmt lint test build swagger

help:
	@printf "%-12s %s\n" "help" "Show available local development commands."
	@printf "%-12s %s\n" "install" "Sync module dependencies with go mod tidy/download."
	@printf "%-12s %s\n" "dev" "Run the CLI app from ./cmd/networkcli."
	@printf "%-12s %s\n" "fmt" "Format code with gci, gofumpt, and golines via go tool."
	@printf "%-12s %s\n" "lint" "Run golangci-lint with the repo config via go tool."
	@printf "%-12s %s\n" "test" "Run the Go test suite."
	@printf "%-12s %s\n" "build" "Build the app to $(BIN)."
	@printf "%-12s %s\n" "swagger" "Generate OpenAPI docs with swag via go tool."

install:
	go mod tidy
	go mod download

dev:
	go run $(CMD_PATH)

fmt:
	go tool $(GCI_TOOL) write --skip-generated -s standard -s default -s "prefix($(MODULE))" .
	go tool $(GOFUMPT_TOOL) -w .
	go tool $(GOLINES_TOOL) -w --max-len=100 .

lint:
	go tool $(GOLANGCI_LINT_TOOL) run

test:
	go test ./...

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN) $(CMD_PATH)

run: build
	./$(BIN)

swagger:
	GOCACHE=/tmp/topologyinventory-go-build go tool swag init -g cmd/app/main.go -o docs/swagger --parseInternal
