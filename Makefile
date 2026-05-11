.PHONY: all go-check fmt vet test test-unit test-integration deps build lint quality ci clean

SHELL := /bin/bash

DEFAULT_GO_BIN := /Users/pkcha/sdk/go1.26.2/bin/go

GO_BIN ?= $(DEFAULT_GO_BIN)

ifeq ($(GO_BIN), $(DEFAULT_GO_BIN))
	GOROOT_OVERRIDE := /Users/pkcha/sdk/go1.26.2
endif

GOFMT_BIN := $(patsubst %go, %gofmt, $(GO_BIN))

UNIT_TEST_PKGS := ./config/... ./dto/... ./micro/... ./middleware/... ./network/... ./redis ./utility/... ./mongo/...
INTEGRATION_TEST_PKGS := ./mongo/... ./postgres/... ./redis/...
BUILD_TARGETS := ./config/... ./dto/... ./micro/... ./middleware/... ./network/... ./utility/...

default: quality

define run-go
	$(if $(GOROOT_OVERRIDE),GOROOT=$(GOROOT_OVERRIDE) ,)$(GO_BIN) $(1)
endef

define run-gofmt
	$(if $(GOROOT_OVERRIDE),GOROOT=$(GOROOT_OVERRIDE) ,)$(GOFMT_BIN) $(1)
endef

go-check:
	@echo "==> Go toolchain"
	@echo "GO_BIN: $(GO_BIN)"
	@if [ -n "$(GOROOT_OVERRIDE)" ]; then \
		echo "GOROOT: $(GOROOT_OVERRIDE)"; \
	else \
		echo "GOROOT: (system default)"; \
	fi
	@echo "Command: $(call run-go,version)"
	@$(call run-go,version)

help:
	@echo "Available targets:"
	@echo "  go-check     - Show Go toolchain info"
	@echo "  fmt          - Check Go code formatting"
	@echo "  vet          - Run go vet on core packages"
	@echo "  test-unit    - Run unit tests only"
	@echo "  test-integration - Run integration tests"
	@echo "  test         - Run all tests"
	@echo "  deps         - Check dependency integrity"
	@echo "  build        - Build core packages"
	@echo "  lint         - Run all static checks (fmt, vet)"
	@echo "  quality      - Run all quality checks (lint, test-unit, deps, build)"
	@echo "  ci           - Alias for quality"
	@echo "  clean        - Remove test cache"
	@echo ""
	@echo "Environment variables:"
	@echo "  GO_BIN       - Path to go binary (default: $(DEFAULT_GO_BIN))"

fmt: go-check
	@echo "==> Checking code formatting..."
	@echo "Command: $(call run-gofmt,-l .)"
	@unformatted=$$($(call run-gofmt,-l .)); \
	if [ -n "$$unformatted" ]; then \
		echo "ERROR: Unformatted files found:"; \
		echo "$$unformatted"; \
		echo ""; \
		echo "Run 'gofmt -w' on these files to fix:"; \
		for f in $$unformatted; do \
			echo "  gofmt -w $$f"; \
		done; \
		exit 1; \
	else \
		echo "All files are properly formatted"; \
	fi

vet: go-check
	@echo "==> Running go vet on core packages..."
	@echo "Command: $(call run-go,vet -v $(BUILD_TARGETS))"
	@$(call run-go,vet -v $(BUILD_TARGETS))

test-unit: go-check
	@echo "==> Running unit tests..."
	@echo "Command: $(call run-go,test -v -count=1 $(UNIT_TEST_PKGS))"
	@$(call run-go,test -v -count=1 $(UNIT_TEST_PKGS))

test-integration: go-check
	@echo "==> Running integration tests..."
	@echo "Command: $(call run-go,test -v -count=1 $(INTEGRATION_TEST_PKGS))"
	@$(call run-go,test -v -count=1 $(INTEGRATION_TEST_PKGS))

test: go-check
	@echo "==> Running all tests..."
	@echo "Command: $(call run-go,test -v -count=1 ./...)"
	@$(call run-go,test -v -count=1 ./...)

deps: go-check
	@echo "==> Checking dependency integrity..."
	@TMP_DIR=$$(mktemp -d); \
	cp go.mod $$TMP_DIR/go.mod.original; \
	cp go.sum $$TMP_DIR/go.sum.original 2>/dev/null || true; \
	echo "Command: $(call run-go,mod tidy)"; \
	$(call run-go,mod tidy); \
	MOD_CHANGED=0; \
	if ! diff -q go.mod $$TMP_DIR/go.mod.original > /dev/null 2>&1; then \
		MOD_CHANGED=1; \
		echo "go.mod differs from expected"; \
		echo "--- diff go.mod ---"; \
		diff -u $$TMP_DIR/go.mod.original go.mod || true; \
	fi; \
	SUM_CHANGED=0; \
	if [ -f $$TMP_DIR/go.sum.original ]; then \
		if ! diff -q go.sum $$TMP_DIR/go.sum.original > /dev/null 2>&1; then \
			SUM_CHANGED=1; \
			echo "go.sum differs from expected"; \
			echo "--- diff go.sum ---"; \
			diff -u $$TMP_DIR/go.sum.original go.sum || true; \
		fi; \
	else \
		if [ -f go.sum ]; then \
			SUM_CHANGED=1; \
			echo "go.sum was created but not expected"; \
		fi; \
	fi; \
	cp $$TMP_DIR/go.mod.original go.mod; \
	if [ -f $$TMP_DIR/go.sum.original ]; then \
		cp $$TMP_DIR/go.sum.original go.sum; \
	else \
		rm -f go.sum; \
	fi; \
	rm -rf $$TMP_DIR; \
	if [ $$MOD_CHANGED -eq 1 ] || [ $$SUM_CHANGED -eq 1 ]; then \
		echo ""; \
		echo "ERROR: go.mod/go.sum are not consistent"; \
		echo "Run 'go mod tidy' and commit changes"; \
		exit 1; \
	else \
		echo "Dependencies are consistent"; \
	fi

build: go-check
	@echo "==> Building core packages..."
	@echo "Command: $(call run-go,build -v $(BUILD_TARGETS))"
	@$(call run-go,build -v $(BUILD_TARGETS))

lint: fmt vet

quality: lint test-unit deps build

ci: quality

clean: go-check
	@echo "==> Cleaning test cache..."
	@echo "Command: $(call run-go,clean -testcache)"
	@$(call run-go,clean -testcache)
