SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

.DEFAULT_GOAL := help

.PHONY: help run build test

help:
	@grep -E '^[a-zA-Z_-]+:.*## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

run: ## Start the bot locally
	@if [[ -z "$${DISCORD_TOKEN:-}" ]]; then \
	  read -rsp 'Discord token: ' DISCORD_TOKEN; \
	  printf 'loading...\n'; \
	  export DISCORD_TOKEN; \
	fi; \
	go run ./cmd/vacant

build: ## Build the bot into bin/
	@mkdir -p bin
	go build -o bin/vacant ./cmd/vacant

test: ## Run Go tests with pipeline flags
	go test -v -race -shuffle=on -count=1 ./...
