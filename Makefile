.PHONY: test lint check fmt help

test: ## Run unit tests with race detector
	go test -race -timeout 120s ./...

lint: ## Run golangci-lint and the ast-grep rules (both must be installed)
	golangci-lint run
	GOOS=js GOARCH=wasm golangci-lint run ./playground/wasm
	ast-grep test --skip-snapshot-tests
	ast-grep scan

check: lint test ## Run every CI check that does not need the network
	go mod tidy -diff
	test -z "$$(gofmt -s -l .)"
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./playground/wasm
	go fix -diff ./...
	GOOS=js GOARCH=wasm go fix -diff ./playground/wasm

fmt: ## Format code
	gofmt -s -w .

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'
