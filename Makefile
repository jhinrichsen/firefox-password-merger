GO ?= CGO_ENABLED=0 go

BINARY_NAME=fpm
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
# Hardening flags: -s (strip symbol table), -w (strip DWARF debug info)
# CGO_ENABLED=0 ensures pure static Go binary (no C dependencies, no external linker)
# See: https://pkg.go.dev/cmd/link for detailed flag documentation
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)"

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

all: tidy build ## Lint and build

.PHONY: build
build: ## Build the binary (reproducible)
	$(GO) build $(LDFLAGS) -trimpath -buildvcs=false -o $(BINARY_NAME)

.PHONY: clean
clean: ## Remove build artifacts
	$(GO) clean
	-rm -f \
		$(BINARY_NAME) \
		coverage.out \
		coverage.xml \
		test.log \
		sbom.json \
		sbom.xml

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

.PHONY: sbom
sbom: ## Generate SBOM in CycloneDX format
	@echo "Generating SBOM (Software Bill of Materials)..."
	$(GO) run github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@latest app -json -output sbom.json
	$(GO) run github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@latest app -output sbom.xml
	@echo "Generated: sbom.json, sbom.xml"

.PHONY: slsa
slsa: ## Generate SLSA provenance (build attestation)
	@echo "TODO: SLSA provenance generation"
	@echo "SLSA (Supply-chain Levels for Software Artifacts) ensures build integrity."
	@echo "Implementation requires:"
	@echo "  1. Hermetic build environment (containerized builds)"
	@echo "  2. Build provenance generation with slsa-github-generator or slsa-verifier"
	@echo "  3. Signed attestations linking source -> binary"
	@echo "  4. Integration with CI/CD pipeline (GitLab CI or GitHub Actions)"
	@echo ""
	@echo "For now, use reproducible builds with: make build"
	@echo "See: https://slsa.dev/spec/v1.0/requirements"

.PHONY: trivy
trivy: ## Scan with Trivy for vulnerabilities and misconfigurations
	@echo "Scanning with Trivy..."
	$(GO) run github.com/aquasecurity/trivy/cmd/trivy@latest fs --scanners vuln,misconfig,secret .
	$(GO) run github.com/aquasecurity/trivy/cmd/trivy@latest config .

.PHONY: semgrep
semgrep: ## Run Semgrep SAST
	@echo "Running Semgrep static analysis..."
	@command -v semgrep >/dev/null 2>&1 || (echo "ERROR: semgrep not installed. Install from https://semgrep.dev/docs/getting-started/" && exit 1)
	semgrep scan --config=auto --config=p/golang --config=p/security-audit

.PHONY: security
security: vulncheck trivy semgrep ## Run all security scans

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

