GOLANGCI_LINT  := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK    := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
ACTIONLINT     := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
GORELEASER     := go run github.com/goreleaser/goreleaser/v2@v2.20.6
FUZZTIME       ?= 30s

.PHONY: help check lint test test-short fuzz bench vuln wasm samples image snapshot

help: ## List the targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | expand -t 14

check: lint test wasm vuln ## Everything CI runs, apart from the image

lint: ## Formatting, static analysis, workflows, tidy go.mod
	$(GOLANGCI_LINT) run
	$(ACTIONLINT)
	go mod tidy -diff

test: ## All tests; needs Chrome
	go test -race -count=1 ./...

test-short: ## Tests that need no browser
	go test -short ./...

fuzz: ## Fuzz the markdown pipeline
	go test -run '^$$' -fuzz FuzzHTML -fuzztime $(FUZZTIME) .

bench: ## Time one document
	go test -run '^$$' -bench . .

vuln: ## Known vulnerabilities in dependencies
	$(GOVULNCHECK) ./...

wasm: ## HTML must keep compiling to WebAssembly; tests the web entry point in Node
	GOOS=js GOARCH=wasm go build . ./cmd/elegantpdf-wasm
	GOOS=js GOARCH=wasm go test -count=1 -exec="$$(go env GOROOT)/lib/wasm/go_js_wasm_exec" ./cmd/elegantpdf-wasm

samples: ## Re-render examples and the README picture
	./scripts/samples.sh

image: ## Build the Docker image
	docker build -t elegantpdf .

snapshot: ## Try the release build without publishing
	$(GORELEASER) release --snapshot --clean --skip=sbom
