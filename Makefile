.PHONY: all fmt-check vet test test-short test-race deps build quality clean

SDK_GO := /Users/pkcha/sdk/go1.26.2
GO ?= $(SDK_GO)/bin/go
GOFMT ?= $(SDK_GO)/bin/gofmt
GOFLAGS ?=

CORE_PACKAGES ?= \
	./config/... \
	./dto/... \
	./micro/... \
	./middleware/... \
	./mongo/... \
	./network/... \
	./postgres/... \
	./redis/... \
	./utility/...

TMP_DIR := /tmp/goserve-deps-check
MOD_FILE := go.mod
SUM_FILE := go.sum

all: quality

quality: fmt-check vet deps build test-short

fmt-check:
	@echo "=== Running format check ==="
	@unformatted=$$($(GOFMT) -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "❌ Format check failed - unformatted files:"; \
		echo "$$unformatted"; \
		echo ""; \
		echo "Diff for first file:"; \
		first_file=$$(echo "$$unformatted" | head -1); \
		$(GOFMT) -d "$$first_file" | head -50; \
		exit 1; \
	else \
		echo "✅ Format check passed"; \
	fi

vet:
	@echo "=== Running go vet ==="
	@$(GO) vet $(GOFLAGS) $(CORE_PACKAGES) || { \
		echo "❌ go vet failed"; \
		exit 1; \
	}
	@echo "✅ go vet passed"

deps:
	@echo "=== Running dependency check ==="
	@$(GO) mod verify || { \
		echo "❌ Dependency verification failed"; \
		exit 1; \
	}
	@echo "✅ Dependencies verified"
	
	@echo "=== Checking go mod tidy consistency ==="
	@mkdir -p $(TMP_DIR)
	@cp $(MOD_FILE) $(TMP_DIR)/$(MOD_FILE).bak
	@cp $(SUM_FILE) $(TMP_DIR)/$(SUM_FILE).bak
	
	@$(GO) mod tidy || { \
		echo "❌ go mod tidy failed"; \
		cp $(TMP_DIR)/$(MOD_FILE).bak $(MOD_FILE); \
		cp $(TMP_DIR)/$(SUM_FILE).bak $(SUM_FILE); \
		rm -rf $(TMP_DIR); \
		exit 1; \
	}
	
	@if ! diff -q $(MOD_FILE) $(TMP_DIR)/$(MOD_FILE).bak > /dev/null 2>&1 || \
	    ! diff -q $(SUM_FILE) $(TMP_DIR)/$(SUM_FILE).bak > /dev/null 2>&1; then \
		echo "❌ go.mod or go.sum would be modified by go mod tidy"; \
		echo ""; \
		echo "=== go.mod diff ==="; \
		diff -u $(TMP_DIR)/$(MOD_FILE).bak $(MOD_FILE) || true; \
		echo ""; \
		echo "=== go.sum diff ==="; \
		diff -u $(TMP_DIR)/$(SUM_FILE).bak $(SUM_FILE) || true; \
		cp $(TMP_DIR)/$(MOD_FILE).bak $(MOD_FILE); \
		cp $(TMP_DIR)/$(SUM_FILE).bak $(SUM_FILE); \
		rm -rf $(TMP_DIR); \
		exit 1; \
	fi
	
	@cp $(TMP_DIR)/$(MOD_FILE).bak $(MOD_FILE)
	@cp $(TMP_DIR)/$(SUM_FILE).bak $(SUM_FILE)
	@rm -rf $(TMP_DIR)
	@echo "✅ go mod tidy check passed - no changes needed"

test:
	@echo "=== Running tests ==="
	@$(GO) test $(GOFLAGS) -v $(CORE_PACKAGES) || { \
		echo "❌ Tests failed"; \
		exit 1; \
	}
	@echo "✅ Tests passed"

test-short:
	@echo "=== Running short tests (skipping integration) ==="
	@$(GO) test $(GOFLAGS) -v -short $(CORE_PACKAGES) || { \
		echo "❌ Short tests failed"; \
		exit 1; \
	}
	@echo "✅ Short tests passed"

test-race:
	@echo "=== Running tests with race detector ==="
	@$(GO) test $(GOFLAGS) -race -v $(CORE_PACKAGES) || { \
		echo "❌ Race tests failed"; \
		exit 1; \
	}
	@echo "✅ Race tests passed"

build:
	@echo "=== Running build verification ==="
	@for pkg in $(CORE_PACKAGES); do \
		echo "Building $$pkg"; \
		$(GO) build $(GOFLAGS) $$pkg || { \
			echo "❌ Build failed for $$pkg"; \
			exit 1; \
		}; \
	done
	@echo "✅ Build verification passed"

clean:
	@echo "=== Cleaning ==="
	@$(GO) clean
	@rm -rf $(TMP_DIR)
	@echo "✅ Cleaned"
