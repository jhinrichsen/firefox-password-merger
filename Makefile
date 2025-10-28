GO ?= CGO_ENABLED=0 go

BINARY_NAME=fpm
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT)"

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

all: tidy build ## Lint and build

.PHONY: build
build: ## Build the binary
	$(GO) build $(LDFLAGS) -o $(BINARY_NAME)

.PHONY: clean
clean: ## Remove build artifacts
	$(GO) clean
	-rm -f \
		$(BINARY_NAME) \
		coverage.out \
		coverage.xml \
		test.log

$(HOME)/.local/bin/$(BINARY_NAME): $(BINARY_NAME)
	cp $(BINARY_NAME) $@

.PHONY: install
install: $(HOME)/.local/bin/$(BINARY_NAME) ## Install the binary to ~/.local/bin

.PHONY: test
test: ## Run tests
	$(GO) test -v ./...

.PHONY: run
run: build ## Build and run with help
	./$(BINARY_NAME) --help

fmt: ## Format code
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

.PHONY: lint
lint: ## Run golangci-lint
	$(GO) run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.62.2 run ./...

.PHONY: vulncheck
vulncheck: ## Check for known vulnerabilities
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

.PHONY: tidy
tidy: ## Format, vet, and lint
	test -z "$$(gofmt -l .)"
	$(GO) vet ./...
	$(GO) run github.com/golangci/golangci-lint/cmd/golangci-lint@v1.62.2 run ./...

.PHONY: coverage
coverage: ## Generate coverage report (local + CI formats)
	$(GO) test -coverprofile=coverage.out -covermode=count ./...
	$(GO) tool cover -func=coverage.out
	@echo ""
	@echo "Generating CI coverage XML (Cobertura format)..."
	@$(GO) run github.com/boumenot/gocover-cobertura@latest < coverage.out > coverage.xml || echo "Note: gocover-cobertura not available (optional for CI)"

.PHONY: dists
dists: ## Build for multiple platforms
	GOOS=linux GOARCH=amd64 $(MAKE) dist
	GOOS=linux GOARCH=arm64 $(MAKE) dist
	GOOS=darwin GOARCH=amd64 $(MAKE) dist
	GOOS=darwin GOARCH=arm64 $(MAKE) dist
	GOOS=windows GOARCH=amd64 $(MAKE) dist
	GOOS=windows GOARCH=arm64 $(MAKE) dist

.PHONY: dist
dist:
	$(GO) build $(LDFLAGS) -o dists/$(GOOS)/$(GOARCH)/$(BINARY_NAME) -trimpath

