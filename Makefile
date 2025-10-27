GO ?= CGO_ENABLED=0 go

.PHONY: build clean install test help

BINARY_NAME=fpm
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT)"

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the binary
	$(GO) build $(LDFLAGS) -o $(BINARY_NAME)

clean: ## Remove build artifacts
	$(GO) clean
	-rm -f \
		$(BINARY_NAME) \
		coverage.txt \
		test.log

install: build ## Install the binary to $GOPATH/bin
	$(GO) install $(LDFLAGS)

test: ## Run tests
	$(GO) test -v ./...

bench: ## Run benchmarks
	$(GO) test -bench=. -run="" -benchmem

run: build ## Build and run with example args
	./$(BINARY_NAME) --help

fmt: ## Format code
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

.PHONY: staticcheck
staticcheck: ## Install and run staticcheck
	which staticcheck || $(GO) install honnef.co/go/tools/cmd/staticcheck@latest
	staticcheck ./...

.PHONY: tidy
tidy: staticcheck ## Format, vet, and lint
	test -z "$$(gofmt -l .)"
	$(GO) vet ./...
	staticcheck ./...

all: tidy build ## Lint and build
