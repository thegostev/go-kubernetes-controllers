BINARY_NAME ?= controller
DOCKER_IMAGE ?= go-kubernetes-controllers
DOCKER_TAG ?= dev
NAMESPACE ?= default

.PHONY: help build clean test test-coverage integration lint fmt vet check install dev all docker-build chart

help: ## List commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the CLI
	go build -o $(BINARY_NAME) .

test: ## Run unit tests without a cluster
	go test ./...

vet: ## Check Go code
	go vet ./...

check: test vet build ## Verify a fresh checkout
	./$(BINARY_NAME) --help

dev: build ## Observe Deployments in NAMESPACE without leader election
	./$(BINARY_NAME) server --namespace "$(NAMESPACE)" --disable-leader-election

test-coverage: ## Write coverage.html
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

integration: ## Run envtest with KUBEBUILDER_ASSETS
	go test -tags=integration ./pkg/...

lint: ## Run golangci-lint
	golangci-lint run

fmt: ## Format Go files
	go fmt ./...

install: ## Download modules
	go mod download

docker-build: ## Build a local image
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

chart: ## Check the chart without installing it
	helm lint charts/app --set image.repository=$(DOCKER_IMAGE),image.tag=$(DOCKER_TAG)
	helm template demo charts/app --namespace demo --set image.repository=$(DOCKER_IMAGE),image.tag=$(DOCKER_TAG) >/dev/null

clean: ## Remove local build outputs
	rm -f $(BINARY_NAME) coverage.out coverage.html

all: check
