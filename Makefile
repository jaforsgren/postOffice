BINARY_NAME := postOffice
MODULE := github.com/jaforsgren/postOffice
MAIN_PACKAGE := ./cmd/postoffice
# go install names the binary after its directory (postoffice), so install builds into GOPATH/bin
# to keep the postOffice name.
INSTALL_DIR := $(shell go env GOPATH)/bin

VERSION ?= dev
GIT_COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -ldflags "-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.GitCommit=$(GIT_COMMIT) \
	-X $(MODULE)/internal/version.BuildDate=$(BUILD_DATE)"

KIT_CANONICAL := ../LGTMFaster/internal/ui/kit
KIT_DIR := internal/ui/kit

EXAMPLES_DIR := examples
MERGE_OUT_DIR := bin

.DEFAULT_GOAL := help

# App-specific targets.

.PHONY: release-check snapshot merge-collections-force merge-collections-keep merge-env-force merge-env-keep

release-check: ## Validate .goreleaser.yaml (needs goreleaser)
	goreleaser check

snapshot: ## Build every release archive locally into dist/ without publishing (needs goreleaser)
	goreleaser release --snapshot --clean

merge-collections-force: build ## Merge example collections (api-testing-workflow.json + servicebus-events.json), src wins conflicts, grouped by collection name
	mkdir -p $(MERGE_OUT_DIR)
	./$(BINARY_NAME) -m $(EXAMPLES_DIR)/api-testing-workflow.json $(EXAMPLES_DIR)/servicebus-events.json --forceMerge -g -o $(MERGE_OUT_DIR)/merged-collection-force.json

merge-collections-keep: build ## Merge example collections (api-testing-workflow.json + servicebus-events.json), dst wins conflicts, grouped by collection name
	mkdir -p $(MERGE_OUT_DIR)
	./$(BINARY_NAME) -m $(EXAMPLES_DIR)/api-testing-workflow.json $(EXAMPLES_DIR)/servicebus-events.json --keep-original -g -o $(MERGE_OUT_DIR)/merged-collection-keep.json

merge-env-force: build ## Merge example environments (test-environment.json + servicebus-emulator.env.json), src wins conflicts
	mkdir -p $(MERGE_OUT_DIR)
	./$(BINARY_NAME) -m $(EXAMPLES_DIR)/test-environment.json $(EXAMPLES_DIR)/servicebus-emulator.env.json --forceMerge -o $(MERGE_OUT_DIR)/merged-env-force.json

merge-env-keep: build ## Merge example environments (test-environment.json + servicebus-emulator.env.json), dst wins conflicts
	mkdir -p $(MERGE_OUT_DIR)
	./$(BINARY_NAME) -m $(EXAMPLES_DIR)/test-environment.json $(EXAMPLES_DIR)/servicebus-emulator.env.json --keep-original -o $(MERGE_OUT_DIR)/merged-env-keep.json

# Shared targets: the same recipes in LGTMFaster, cmdban and postOffice.

.PHONY: build test lint fmt tidy install clean help kit-diff

build: ## Build the binary with version information
	go build $(LDFLAGS) -o $(BINARY_NAME) $(MAIN_PACKAGE)

test: ## Run the tests with the race detector and coverage
	go test -race -coverprofile=coverage.out ./...

lint: ## Run golangci-lint with .golangci.yml (needs golangci-lint)
	golangci-lint run

fmt: ## Format the code
	gofmt -w .

tidy: ## Tidy go.mod and go.sum
	go mod tidy

install: ## Install the binary into $GOPATH/bin
	go build $(LDFLAGS) -o $(INSTALL_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

clean: ## Remove build artifacts
	rm -f $(BINARY_NAME) coverage.out
	go clean

help: ## Show the targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

kit-diff: ## Diff the UI kit against the canonical copy in LGTMFaster
	diff -r $(KIT_CANONICAL) $(KIT_DIR)
