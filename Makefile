# Build, test and install tt. Recipes run in pwsh (native Windows GNU make). Start with:  make help

SHELL       := pwsh.exe
.SHELLFLAGS := -NoProfile -NoLogo -Command

# go-flags uses /x options on Windows unless built with forceposix: always use -x / --xx.
export GOFLAGS := -tags=forceposix

# Machine-specific settings, not committed (e.g. export TIMETRACK_DIR := H:/ttrack).
-include local.mk

PREFIX ?= $(USERPROFILE)/.local/bin
BIN    := tt.exe
TRUN   ?= go test

.PHONY: help build install test rest cover vet clean

# `make help` prints the `##@` lines as section headers and `target: ## text` as entries, in file order.
.DEFAULT_GOAL := help

##@ build

build: ## build tt.exe (stripped, dashed options)
	go build -ldflags='-s -w' -o $(BIN) ./cmd/tt

install: build ## copy tt.exe to PREFIX/tt (default ~/.local/bin)
	@New-Item -ItemType Directory -Force '$(PREFIX)' | Out-Null
	Copy-Item -Force $(BIN) '$(PREFIX)/tt'

##@ test

test: ## run all tests (TRUN=richgo test for colors)
	$(TRUN) ./...

rest: ## run all tests through richgo
	$(MAKE) test TRUN='richgo test'

cover: ## run all tests with coverage
	$(TRUN) -cover ./...

vet: ## go vet all packages
	go vet ./...

##@ other

help: ## this list
	@Select-String -Path Makefile -Pattern '^##@ (.*)', '^([a-z-]+):.*## (.*)' | ForEach-Object { $$g = $$_.Matches[0].Groups; if ($$_.Line.StartsWith('##@')) { ''; $$g[1].Value } else { '  {0,-8} {1}' -f $$g[1].Value, $$g[2].Value } }

clean: ## remove tt.exe and the test cache
	go clean -testcache
	Remove-Item -Force -ErrorAction Ignore $(BIN)
