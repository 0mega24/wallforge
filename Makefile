# wallforge: `make` or `make help` lists the targets.

# ---- Shell and make behaviour ------------------------------------------------
SHELL         := bash
.SHELLFLAGS   := -euo pipefail -c
.DELETE_ON_ERROR:
.DEFAULT_GOAL := help
MAKEFLAGS     += --warn-undefined-variables --no-builtin-rules --no-print-directory
.SUFFIXES:

# Builds and tests run at low CPU and IO priority, so the desktop stays usable. LOWPRIO=0 turns it off.
LOWPRIO ?= 1
ifeq ($(LOWPRIO),1)
$(shell renice -n 19 -p $$PPID >/dev/null 2>&1; ionice -c 3 -p $$PPID >/dev/null 2>&1)
endif
# Use the dev shell when not in it already.
IN_NIX_SHELL ?=
ifeq ($(IN_NIX_SHELL),)
DEV ?= nix develop -c
else
DEV ?=
endif

# ---- Project ----------------------------------------------------------------
BINARY  := wallforge
MODULE  := $(shell awk '/^module /{print $$2; exit}' go.mod)
PKG     := ./cmd/$(BINARY)
BIN_DIR := bin

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

# The same values as .goreleaser.yaml.
LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

GO          ?= go
BUILD_FLAGS ?= -trimpath
ARGS        ?=
RUN         ?=

# Fail early with a clear message if a tool is missing. Skipped when DEV enters the shell.
need = $(if $(DEV),,@command -v $(1) >/dev/null 2>&1 || { echo "error: '$(1)' not found. Run 'nix develop'."; exit 1; })

# ---- Help ---------------------------------------------------------------------
.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "; printf "Usage: make <target> [VAR=value]\n\n"} \
	  /^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)} \
	  /^[a-zA-Z0-9_.-]+:.*?## / {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Build
.PHONY: build
build: ## Build bin/wallforge
	$(DEV) $(GO) build $(BUILD_FLAGS) -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(BINARY) $(PKG)

.PHONY: run
run: ## Run wallforge with ARGS, e.g. make run ARGS="1e1e2e f5c2e7 -o w.svg"
	$(DEV) $(GO) run $(BUILD_FLAGS) -ldflags '$(LDFLAGS)' $(PKG) $(ARGS)

.PHONY: clean
clean: ## Remove build output
	rm -rf $(BIN_DIR) dist

##@ Quality
.PHONY: fmt
fmt: ## Format Go and Nix files
	$(DEV) gofmt -w .
	git ls-files -z '*.nix' | xargs -0r $(DEV) nixfmt

.PHONY: fmt-check
fmt-check: ## Fail if any file needs formatting
	@out="$$($(DEV) gofmt -l .)"; if [[ -n "$$out" ]]; then echo "$$out"; exit 1; fi
	git ls-files -z '*.nix' | xargs -0r $(DEV) nixfmt --check

.PHONY: lint
lint: vet lint-actions ## Run all linters

.PHONY: vet
vet: ## Run go vet
	$(DEV) $(GO) vet ./...

.PHONY: lint-actions
lint-actions: ## actionlint (syntax) and zizmor (security) on the workflows
	$(DEV) actionlint
	$(DEV) zizmor --offline --quiet .github/workflows

##@ Tests
.PHONY: test
test: ## Tests with the race detector (RUN=regex to filter)
	$(DEV) env CGO_ENABLED=1 $(GO) test -race -count=1 $(if $(RUN),-run '$(RUN)') ./...

##@ Aggregate
.PHONY: quick
quick: fmt-check ## No-compile checks

.PHONY: check
check: ## Merge gate: quick, then lint, test and build in parallel (what CI runs)
	$(MAKE) quick
	$(MAKE) -j3 --output-sync=target lint test build

##@ Docs
.PHONY: gallery
gallery: build ## Render the pictures of the docs in docs/gallery again
	$(DEV) sh docs/gallery/make.sh

##@ Release
.PHONY: snapshot
snapshot: ## Build the archives and packages locally in dist/ (no publish)
	$(call need,goreleaser)
	$(DEV) goreleaser release --snapshot --clean

.PHONY: release
release: ## Publish a draft GitHub release for the current v* tag (the release workflow runs it)
	$(call need,goreleaser)
	$(DEV) goreleaser release --clean
