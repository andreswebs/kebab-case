APP_NAME    := kebab-case
SRC_DIR     := $(CURDIR)
BIN_DIR     := $(CURDIR)/bin
LDFLAGS     := -s -w -buildid=
BUILDFLAGS  := -trimpath
HOST_OS     := $(shell go env GOOS)
HOST_ARCH   := $(shell go env GOARCH)
LOCAL_BIN   := $(BIN_DIR)/$(APP_NAME)-$(HOST_OS)-$(HOST_ARCH)

.PHONY: help build build-local \
        test test-race vet fmt fmt-check lint validate \
        clean run

help: ## List available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

build: validate clean build-local ## Run all checks, then build for current platform

build-local: | $(BIN_DIR) ## Build local binary
	cd $(SRC_DIR) && CGO_ENABLED=0 GOOS=$(HOST_OS) GOARCH=$(HOST_ARCH) go build $(BUILDFLAGS) -ldflags="$(LDFLAGS)" -o $(LOCAL_BIN) .

$(BIN_DIR):
	mkdir -p $(BIN_DIR)

run: ## Run locally with build flags
	cd $(SRC_DIR) && go run $(BUILDFLAGS) -ldflags="$(LDFLAGS)" .

test: ## Run tests
	cd $(SRC_DIR) && go test ./...

test-race: ## Run tests with race detector
	cd $(SRC_DIR) && go test -race ./...

vet: ## Run go vet
	cd $(SRC_DIR) && go vet ./...

fmt: ## Format Go code
	cd $(SRC_DIR) && gofmt -w .

fmt-check: ## Check Go formatting
	@cd $(SRC_DIR) && test -z "$$(gofmt -l .)" || (echo "files not formatted:"; gofmt -l .; exit 1)

lint: ## Run linter
	cd $(SRC_DIR) && golangci-lint run ./...

# The race detector is part of the gate because apply renames concurrently.
validate: fmt-check vet lint test-race ## Run all checks

clean: ## Remove local binary
	rm -f $(LOCAL_BIN)
