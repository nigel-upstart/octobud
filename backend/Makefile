# Get Go bin directory for tools installed via go install
# GOBIN takes precedence over GOPATH/bin if set
GOBIN := $(shell go env GOBIN)
GOPATH_BIN := $(shell go env GOPATH)/bin
GO_TOOL_BIN := $(if $(GOBIN),$(GOBIN),$(GOPATH_BIN))
SQLC := $(GO_TOOL_BIN)/sqlc
MOCKGEN := $(GO_TOOL_BIN)/mockgen
GOOSE := $(GO_TOOL_BIN)/goose

.PHONY: install-tools dev test test-integration lint format generate-sqlc generate-mocks generate-api generate

# Pinned tool versions - update these when upgrading tools
GOOSE_VERSION := v3.27.0
SQLC_VERSION := v1.30.0
MOCKGEN_VERSION := v0.6.0

install-tools:
	@echo "Installing Go tooling..."
	go install github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	go install go.uber.org/mock/mockgen@$(MOCKGEN_VERSION)

dev:
	CGO_ENABLED=1 go run ./cmd/octobud --no-open

test:
	@mkdir -p web/dist
	@touch web/dist/.gitkeep
	go test ./...

# Run integration tests
test-integration:
	@mkdir -p web/dist
	@touch web/dist/.gitkeep
	@echo "Running integration tests..."
	CGO_ENABLED=1 go test -tags=test,integration -v ./integration/...

# The strict vet tool, built from its own module (../tools/strictvet) so the
# golang.org/x/tools version it pins doesn't touch this module's dependencies.
STRICTVET := $(CURDIR)/bin/strictvet

# Lint with the Go toolchain's own tools: gofmt (simplified), go vet
# (including the build-tagged integration tests), and strictvet (go vet's
# analyzers plus stricter official passes) on non-test code.
lint:
	@mkdir -p web/dist
	@touch web/dist/.gitkeep
	@echo "Checking gofmt -s..."
	@unformatted="$$(gofmt -s -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "These files need formatting (run 'make format'):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	@echo "Running go vet..."
	go vet ./...
	go vet -tags=test,integration ./integration/...
	@echo "Running strict vet on non-test code..."
	go build -C ../tools/strictvet -o $(STRICTVET) .
	$(STRICTVET) -test=false ./...
	GOFLAGS="$$GOFLAGS -tags=test,integration" $(STRICTVET) -test=false ./integration/...
	@echo "✓ Linting complete"

format:
	@echo "Formatting with gofmt -s..."
	gofmt -s -w .
	@echo "✓ Formatting complete"

generate-sqlc:
	$(SQLC) generate -f internal/db/sqlite/sqlc.yaml

generate-mocks:
	@echo "Generating mocks..."
	PATH="$(GO_TOOL_BIN):$$PATH" go generate

# Regenerate the API contract (../api/openapi.json) from internal/api/contract.
# The clients' types are generated from it by the root Makefile's generate-api.
generate-api:
	go generate ./internal/api/contract

generate: generate-sqlc generate-mocks generate-api
	@echo "Code generation complete"
