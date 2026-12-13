SHELL := /bin/bash -o pipefail
.DEFAULT_GOAL := help

ACTIONLINT_VERSION := v1.7.12
COVERAGE_FILE := coverage.txt

.PHONY: help all fmt vet lint actionlint actions-lock actions-lock-check test cover check clean

## help: print this help message
help:
	@echo "Usage:"
	@sed -n 's/^## //p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/  /'

## all: format code and run all checks (including lockfile check)
all: fmt check actions-lock-check

## fmt: format Go source files
fmt:
	gofmt -w -s .

## vet: run go vet
vet:
	go vet ./...

## lint: run golangci-lint
lint:
	golangci-lint run

## actionlint: lint GitHub Actions workflows
actionlint:
	go run github.com/rhysd/actionlint/cmd/actionlint@$(ACTIONLINT_VERSION)

## actions-lock: update GitHub Actions workflow lockfile
actions-lock:
	gh actions-lock

## actions-lock-check: verify GitHub Actions workflow lockfile
actions-lock-check:
	gh actions-lock --no-fix

## test: run unit tests with race detector and coverage
test:
	go test -v -race -coverprofile=$(COVERAGE_FILE) -covermode=atomic ./...

## cover: open coverage profile in browser
cover:
	@test -f $(COVERAGE_FILE) || $(MAKE) test
	go tool cover -html=$(COVERAGE_FILE)

## check: run vet, lint, actionlint, and test
check: vet lint actionlint test

## clean: remove generated coverage files
clean:
	rm -f $(COVERAGE_FILE) coverage.out coverage.html
