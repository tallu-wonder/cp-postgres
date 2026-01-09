# Project Setup
PROJECT_NAME := provider-postgresql
PROJECT_REPO := github.com/crossplane-contrib/provider-postgresql

# Image
REGISTRY ?= crossplane
IMAGE_NAME ?= $(PROJECT_NAME)
IMAGE_TAG ?= latest
IMG ?= $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)

# Go
GO := go
GOFMT := gofmt
GOFLAGS := -v
GO_LDFLAGS := -ldflags="-s -w"

# Kubernetes tools
KUBECTL ?= kubectl
CONTROLLER_GEN ?= $(shell which controller-gen 2>/dev/null || echo "controller-gen")
KUSTOMIZE ?= $(shell which kustomize 2>/dev/null || echo "kustomize")

# Directories
CRD_DIR := package/crds
BIN_DIR := bin

# Go source files
GO_FILES := $(shell find . -type f -name '*.go' -not -path './vendor/*')

.PHONY: all
all: build

##@ General

.PHONY: help
help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: generate
generate: ## Generate code
	$(GO) generate ./...

.PHONY: manifests
manifests: controller-gen ## Generate CRD manifests
	$(CONTROLLER_GEN) crd:crdVersions=v1 paths="./apis/..." output:crd:artifacts:config=$(CRD_DIR)

.PHONY: fmt
fmt: ## Format Go code
	$(GOFMT) -s -w $(GO_FILES)

.PHONY: vet
vet: ## Run go vet
	$(GO) vet ./...

.PHONY: lint
lint: ## Run linters
	golangci-lint run ./...

.PHONY: test
test: ## Run tests
	$(GO) test -race -coverprofile=coverage.out ./...

.PHONY: test-coverage
test-coverage: test ## Show test coverage
	$(GO) tool cover -html=coverage.out

##@ Build

.PHONY: build
build: ## Build the provider binary
	$(GO) build $(GOFLAGS) $(GO_LDFLAGS) -o $(BIN_DIR)/provider ./cmd/provider

.PHONY: build-linux
build-linux: ## Build for Linux
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(GO_LDFLAGS) -o $(BIN_DIR)/provider-linux-amd64 ./cmd/provider

.PHONY: docker-build
docker-build: ## Build Docker image
	docker build -t $(IMG) .

.PHONY: docker-push
docker-push: ## Push Docker image
	docker push $(IMG)

##@ Deployment

.PHONY: install-crds
install-crds: manifests ## Install CRDs into the K8s cluster
	$(KUBECTL) apply -f $(CRD_DIR)

.PHONY: uninstall-crds
uninstall-crds: ## Uninstall CRDs from the K8s cluster
	$(KUBECTL) delete -f $(CRD_DIR)

.PHONY: run
run: ## Run the provider locally
	$(GO) run ./cmd/provider --debug

##@ Dependencies

.PHONY: deps
deps: ## Download Go dependencies
	$(GO) mod download

.PHONY: deps-tidy
deps-tidy: ## Tidy Go dependencies
	$(GO) mod tidy

.PHONY: deps-verify
deps-verify: ## Verify Go dependencies
	$(GO) mod verify

##@ Tools

CONTROLLER_GEN_VERSION := v0.14.0

.PHONY: controller-gen
controller-gen: ## Download controller-gen if necessary
	@if ! command -v controller-gen &> /dev/null; then \
		echo "Installing controller-gen..."; \
		$(GO) install sigs.k8s.io/controller-tools/cmd/controller-gen@$(CONTROLLER_GEN_VERSION); \
	fi

.PHONY: tools
tools: controller-gen ## Install all required tools

##@ Cleanup

.PHONY: clean
clean: ## Clean build artifacts
	rm -rf $(BIN_DIR)
	rm -f coverage.out

.PHONY: clean-all
clean-all: clean ## Clean all artifacts including generated files
	rm -rf $(CRD_DIR)/*.yaml

##@ Release

.PHONY: reviewable
reviewable: deps-tidy fmt vet lint manifests ## Prepare for review
	@echo "Code is reviewable"

.PHONY: check-diff
check-diff: reviewable ## Check for uncommitted changes
	@git diff --exit-code || (echo "Uncommitted changes detected" && exit 1)
