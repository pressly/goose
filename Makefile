# This Makefile must work with GNU Make 3.81, the version that macOS includes.

.DEFAULT_GOAL := help

GO_TEST_FLAGS ?= -race -count=1 -timeout=5m -json

# Pinned tool versions. go run builds each tool one time and then uses the build cache.
# Keep GOLANGCI_LINT_VERSION in sync with .github/workflows/lint.yaml.
TPARSE_VERSION ?= v0.20.0
GOLANGCI_LINT_VERSION ?= v2.16.0

TPARSE = go run github.com/mfridman/tparse@$(TPARSE_VERSION)
GOLANGCI_LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

# Test name pattern for test-integration, for example RUN='^TestPostgres$' or RUN='TestMySQL|TestYDB'.
RUN ?= .

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-18s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

#
# Tests
#

.PHONY: test
test: ## Run unit tests
	go test $(GO_TEST_FLAGS) ./... | $(TPARSE) --follow -sort=elapsed -trimpath=auto -all

.PHONY: test-short
test-short: ## Run unit tests in short mode
	go test -short $(GO_TEST_FLAGS) ./... | $(TPARSE) --follow -sort=elapsed -trimpath=auto

.PHONY: test-integration
test-integration: add-gowork ## Run integration tests (needs Docker), filter with RUN=<pattern>
	go test $(GO_TEST_FLAGS) -run='$(value RUN)' ./internal/testing/integration/... |\
		$(TPARSE) --follow -sort=elapsed -trimpath=auto -all

.PHONY: coverage
coverage: ## Run unit tests with coverage and open the report
	go test $(GO_TEST_FLAGS) -coverprofile=coverage.out ./... | $(TPARSE) --follow -sort=elapsed -trimpath=auto
	go tool cover -html=coverage.out

.PHONY: coverage-lock
coverage-lock: add-gowork ## Run lock tests with coverage (needs Docker) and open the report
	go test -count=1 -coverpkg=./lock/internal/... -coverprofile=coverage.out \
		./lock/internal/... ./internal/testing/integration/locking
	@go tool cover -func=coverage.out | tail -1
	go tool cover -html=coverage.out

#
# Lint and release
#

.PHONY: lint
lint: ## Run golangci-lint
	$(GOLANGCI_LINT) run ./...

.PHONY: lint-fix
lint-fix: ## Run golangci-lint and apply fixes
	$(GOLANGCI_LINT) run --fix ./...

.PHONY: snapshot
snapshot: add-gowork ## Build a release snapshot into dist/ (needs goreleaser v2)
	goreleaser release --snapshot --skip=publish --fail-fast --clean

DOCS_DIST ?= ../goose-docs/dist

.PHONY: sync-docs
sync-docs: ## Update the offline CLI docs from the local docs build
	./scripts/sync-docs.sh "$(DOCS_DIST)"

.PHONY: list-build-tags
list-build-tags: ## List the build tags that remove database drivers
	@echo "Available build tags:"
	@grep -rhoE 'no_[a-zA-Z0-9_]+' ./cmd/goose | sort -u | xargs -n 4 | column -t | sed 's/^/  /'

#
# Dependencies and workspace
#

.PHONY: upgrade-deps
upgrade-deps: ## Upgrade Go dependencies and keep the pins in scripts/go-deps.sh
	@./scripts/go-deps.sh upgrade

.PHONY: check-deps
check-deps: ## Check that pinned Go dependencies are at their pinned versions
	@./scripts/go-deps.sh check

.PHONY: add-gowork
add-gowork: ## Create go.work with all modules in this repository
	@[ -f go.work ] || go work init
	@go work use -r .

.PHONY: remove-gowork
remove-gowork: ## Remove go.work and go.work.sum
	rm -f go.work go.work.sum

#
# Cleanup
#

.PHONY: clean
clean: ## Remove .FAIL golden files, coverage files and dist/
	@find . -type f -name '*.FAIL' -delete
	rm -rf coverage.out coverage.html dist

.PHONY: docker-cleanup
docker-cleanup: ## Remove test containers that the debug option keeps
	@docker ps -aq --filter label=goose_test | xargs -r docker rm -f
