GOLANGCI_LINT  := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK    := go run golang.org/x/vuln/cmd/govulncheck@v1.11.0
ACTIONLINT     := go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12
GORELEASER     := go run github.com/goreleaser/goreleaser/v2@v2.20.6
FUZZTIME       ?= 30s

.PHONY: help check lint test test-short fuzz bench vuln fonts samples image snapshot

help: ## List the targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | expand -t 14

check: lint test vuln ## Everything CI runs, apart from fuzzing and the image

lint: ## Formatting, static analysis, workflows, tidy go.mod
	$(GOLANGCI_LINT) run
	$(ACTIONLINT)
	go mod tidy -diff

test: ## All tests; needs Typst (scripts/install-typst.sh)
	go test -race -count=1 ./...

test-short: ## Tests that need no Typst
	go test -short ./...

fuzz: ## Fuzz the markdown to Typst writer and its string escaping
	go test -run '^$$' -fuzz '^FuzzTypst$$' -fuzztime $(FUZZTIME) .
	go test -run '^$$' -fuzz '^FuzzTypstString$$' -fuzztime $(FUZZTIME) .

bench: ## Time one document
	go test -run '^$$' -bench . .

vuln: ## Known vulnerabilities in dependencies
	$(GOVULNCHECK) ./...

fonts: ## Rebuild the fonts from their pinned originals; needs fontTools
	python3 scripts/fonts.py

samples: ## Re-render examples and the README picture
	./scripts/samples.sh

image: ## Build the Docker image
	docker build -t elegantpdf .

snapshot: ## Try the release build without publishing
	$(GORELEASER) release --snapshot --clean --skip=sbom
