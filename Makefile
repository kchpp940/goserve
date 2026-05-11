.DEFAULT_GOAL := help

DEFAULT_GO_BIN := /Users/pkcha/sdk/go1.26.2/bin/go

GO_BIN ?= $(shell if [ -x "$(DEFAULT_GO_BIN)" ]; then echo "$(DEFAULT_GO_BIN)"; else command -v go 2>/dev/null || echo "go"; fi)

GOROOT_OVERRIDE ?= $(shell dirname $(dir $(GO_BIN)))

export GOROOT := $(GOROOT_OVERRIDE)
export PATH := $(dir $(GO_BIN)):$(PATH)

GO := $(GO_BIN)
GOFMT := $(dir $(GO_BIN))gofmt
GOVET := $(GO) vet
GOLINT ?= golint
STATICCHECK ?= staticcheck

REQUIRED_GO_VERSION := 1.21

COLOR_RESET := \033[0m
COLOR_RED := \033[31m
COLOR_GREEN := \033[32m
COLOR_YELLOW := \033[33m
COLOR_CYAN := \033[36m
COLOR_BOLD := \033[1m

.PHONY: help
help:
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)GoServe 项目 Makefile 帮助$(COLOR_RESET)"
	@echo ""
	@echo "$(COLOR_CYAN)Go 环境配置:$(COLOR_RESET)"
	@echo "  GO_BIN:      $(GO_BIN)"
	@echo "  GOROOT:      $(GOROOT)"
	@echo "  默认路径:    $(DEFAULT_GO_BIN)"
	@echo ""
	@echo "$(COLOR_CYAN)可用目标:$(COLOR_RESET)"
	@echo "  $(COLOR_GREEN)env-check$(COLOR_RESET)       检查 Go 环境和版本一致性"
	@echo "  $(COLOR_GREEN)deps$(COLOR_RESET)            下载项目依赖"
	@echo "  $(COLOR_GREEN)test$(COLOR_RESET)            运行所有单元测试（排除集成测试）"
	@echo "  $(COLOR_GREEN)test-network$(COLOR_RESET)    运行 network 包单元测试"
	@echo "  $(COLOR_GREEN)test-middleware$(COLOR_RESET) 运行 middleware 包单元测试"
	@echo "  $(COLOR_GREEN)test-redis$(COLOR_RESET)      运行 redis 包单元测试"
	@echo "  $(COLOR_GREEN)test-micro$(COLOR_RESET)      运行 micro 包单元测试"
	@echo "  $(COLOR_GREEN)test-all$(COLOR_RESET)        运行所有测试（包括集成测试）"
	@echo "  $(COLOR_GREEN)test-coverage$(COLOR_RESET)   运行测试并生成覆盖率报告"
	@echo "  $(COLOR_GREEN)fmt$(COLOR_RESET)             检查 Go 代码格式（不自动写入）"
	@echo "  $(COLOR_GREEN)fmt-fix$(COLOR_RESET)         检查并自动修复 Go 代码格式"
	@echo "  $(COLOR_GREEN)vet$(COLOR_RESET)             运行 go vet 静态检查"
	@echo "  $(COLOR_GREEN)lint$(COLOR_RESET)            运行 golint（如果已安装）"
	@echo "  $(COLOR_GREEN)staticcheck$(COLOR_RESET)     运行 staticcheck（如果已安装）"
	@echo "  $(COLOR_GREEN)check$(COLOR_RESET)           运行所有静态检查（fmt, vet, lint, staticcheck）"
	@echo "  $(COLOR_GREEN)verify$(COLOR_RESET)          完整验证：静态检查 + 单元测试"
	@echo "  $(COLOR_GREEN)clean$(COLOR_RESET)           清理构建缓存和测试输出"
	@echo ""
	@echo "$(COLOR_CYAN)环境变量覆盖:$(COLOR_RESET)"
	@echo "  自定义 Go 路径:  make <target> GO_BIN=/path/to/go"
	@echo "  自定义 GOROOT:   make <target> GOROOT_OVERRIDE=/path/to/goroot"
	@echo ""
	@echo "$(COLOR_CYAN)示例用法:$(COLOR_RESET)"
	@echo "  make verify"
	@echo "  make test-network"
	@echo "  make test-coverage"
	@echo "  make test-micro GO_BIN=/usr/local/go/bin/go"

.PHONY: env-check
env-check:
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 检查 Go 环境$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)配置的 GO_BIN:$(COLOR_RESET) $(GO_BIN)"
	@echo "$(COLOR_CYAN)配置的 GOROOT:$(COLOR_RESET) $(GOROOT)"
	@echo ""
	@if [ ! -x "$(GO_BIN)" ]; then \
		echo "$(COLOR_RED)✗ 错误: 找不到可执行的 Go 命令$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)尝试的路径:$(COLOR_RESET) $(GO_BIN)"; \
		echo ""; \
		echo "请安装 Go $(REQUIRED_GO_VERSION) 或更高版本，或通过以下方式指定路径:"; \
		echo "  make <target> GO_BIN=/path/to/go"; \
		echo ""; \
		echo "当前默认路径: $(DEFAULT_GO_BIN)"; \
		exit 1; \
	fi
	@GO_VERSION_FULL=$$($(GO_BIN) version 2>&1); \
	if [ $$? -ne 0 ]; then \
		echo "$(COLOR_RED)✗ 错误: 无法执行 Go 命令$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO_BIN) version"; \
		echo "$$GO_VERSION_FULL"; \
		exit 1; \
	fi; \
	GO_VERSION=$$(echo "$$GO_VERSION_FULL" | grep -o 'go[0-9]\+\.[0-9]\+' | cut -c3-); \
	GO_VERSION_MAJOR=$$(echo $$GO_VERSION | cut -d. -f1); \
	GO_VERSION_MINOR=$$(echo $$GO_VERSION | cut -d. -f2); \
	REQUIRED_MAJOR=$$(echo $(REQUIRED_GO_VERSION) | cut -d. -f1); \
	REQUIRED_MINOR=$$(echo $(REQUIRED_GO_VERSION) | cut -d. -f2); \
	if [ $$GO_VERSION_MAJOR -lt $$REQUIRED_MAJOR ] || \
	   [ $$GO_VERSION_MAJOR -eq $$REQUIRED_MAJOR -a $$GO_VERSION_MINOR -lt $$REQUIRED_MINOR ]; then \
		echo "$(COLOR_RED)✗ 错误: Go 版本过旧$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)当前版本:$(COLOR_RESET) $$GO_VERSION"; \
		echo "$(COLOR_YELLOW)最低要求:$(COLOR_RESET) $(REQUIRED_GO_VERSION)"; \
		echo ""; \
		echo "请升级 Go 版本或使用 GO_BIN 变量指定其他版本"; \
		exit 1; \
	fi; \
	GOROOT_FROM_BIN=$$($(GO_BIN) env GOROOT 2>/dev/null); \
	echo "$(COLOR_GREEN)✓ Go 可执行文件:$(COLOR_RESET) $(GO_BIN)"; \
	echo "$(COLOR_GREEN)✓ Go 版本:$(COLOR_RESET) $$(echo $$GO_VERSION_FULL | grep -o 'go[0-9.]\+')"; \
	echo "$(COLOR_GREEN)✓ GOROOT:$(COLOR_RESET) $$GOROOT_FROM_BIN"; \
	echo "$(COLOR_GREEN)✓ GOPATH:$(COLOR_RESET) $$($(GO_BIN) env GOPATH 2>/dev/null || echo 'N/A')"; \
	if [ "$$GOROOT_FROM_BIN" != "$(GOROOT)" ]; then \
		echo ""; \
		echo "$(COLOR_YELLOW)⚠ 警告: GOROOT 不一致$(COLOR_RESET)"; \
		echo "  配置的 GOROOT: $(GOROOT)"; \
		echo "  Go 报告的 GOROOT: $$GOROOT_FROM_BIN"; \
		echo ""; \
		echo "$(COLOR_CYAN)提示:$(COLOR_RESET) 如果遇到问题，可以尝试:"; \
		echo "  make <target> GOROOT_OVERRIDE=$$GOROOT_FROM_BIN"; \
	fi; \
	echo ""; \
	echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ Go 环境检查通过$(COLOR_RESET)"

.PHONY: deps
deps: env-check
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 下载项目依赖$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) mod download"
	@$(GO) mod download
	@echo "$(COLOR_GREEN)✓ 依赖下载完成$(COLOR_RESET)"

.PHONY: test
test: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行所有单元测试（排除集成测试）$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -v -short ./..."
	@$(GO) test -v -short ./... || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -v -short ./..."; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有单元测试包"; \
		echo ""; \
		echo "$(COLOR_YELLOW)提示:$(COLOR_RESET) 运行 'make test-network' 等命令单独测试特定包"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ 所有单元测试通过$(COLOR_RESET)"

.PHONY: test-network
test-network: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 network 包单元测试$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -v -short ./network"
	@$(GO) test -v -short ./network || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -v -short ./network"; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) ./network"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ network 包测试通过$(COLOR_RESET)"

.PHONY: test-middleware
test-middleware: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 middleware 包单元测试$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -v -short ./middleware"
	@$(GO) test -v -short ./middleware || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -v -short ./middleware"; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) ./middleware"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ middleware 包测试通过$(COLOR_RESET)"

.PHONY: test-redis
test-redis: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 redis 包单元测试$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -v -short ./redis"
	@$(GO) test -v -short ./redis || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -v -short ./redis"; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) ./redis"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ redis 包测试通过$(COLOR_RESET)"

.PHONY: test-micro
test-micro: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 micro 包单元测试$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -v -short ./micro"
	@$(GO) test -v -short ./micro || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -v -short ./micro"; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) ./micro"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ micro 包测试通过$(COLOR_RESET)"

.PHONY: test-all
test-all: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行所有测试（包括集成测试）$(COLOR_RESET)"
	@echo "$(COLOR_YELLOW)⚠ 警告: 集成测试可能需要外部数据库连接$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -v ./..."
	@$(GO) test -v ./... || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -v ./..."; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有测试包"; \
		echo ""; \
		echo "$(COLOR_YELLOW)提示:$(COLOR_RESET) 如果是集成测试失败，请确保数据库服务已启动"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ 所有测试通过$(COLOR_RESET)"

.PHONY: test-coverage
test-coverage: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行测试并生成覆盖率报告$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) test -short -coverprofile=coverage.out ./..."
	@$(GO) test -short -coverprofile=coverage.out ./... || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GO) test -short -coverprofile=coverage.out ./..."; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有单元测试包"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo ""
	@echo "$(COLOR_GREEN)✓ 覆盖率报告已生成: coverage.out$(COLOR_RESET)"
	@$(GO) tool cover -func=coverage.out
	@echo ""
	@echo "要查看 HTML 覆盖率报告，请运行: $(COLOR_CYAN)$(GO) tool cover -html=coverage.out$(COLOR_RESET)"

.PHONY: fmt
fmt: env-check
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 检查 Go 代码格式$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOFMT) -l ."
	@FMT_RESULT=$$($(GOFMT) -l . 2>&1); \
	if [ -n "$$FMT_RESULT" ]; then \
		echo "$(COLOR_YELLOW)⚠ 需要格式化的文件:$(COLOR_RESET)"; \
		echo "$$FMT_RESULT"; \
		echo ""; \
		echo "$(COLOR_YELLOW)提示:$(COLOR_RESET) 运行 'make fmt-fix' 自动修复格式问题"; \
		exit 1; \
	else \
		echo "$(COLOR_GREEN)✓ 代码格式检查通过$(COLOR_RESET)"; \
	fi

.PHONY: fmt-fix
fmt-fix: env-check
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 检查并修复 Go 代码格式$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOFMT) -l ."
	@FMT_RESULT=$$($(GOFMT) -l . 2>&1); \
	if [ -n "$$FMT_RESULT" ]; then \
		echo "$(COLOR_YELLOW)需要格式化的文件:$(COLOR_RESET)"; \
		echo "$$FMT_RESULT"; \
		echo ""; \
		echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOFMT) -w ."; \
		echo "$(COLOR_CYAN)正在自动格式化...$(COLOR_RESET)"; \
		$(GOFMT) -w .; \
		echo "$(COLOR_GREEN)✓ 代码格式化完成$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_GREEN)✓ 代码格式检查通过，无需修复$(COLOR_RESET)"; \
	fi

.PHONY: vet
vet: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 go vet 静态检查$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOVET) ./..."
	@$(GOVET) ./... || { \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GOVET) ./..."; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有包"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		exit 1; \
	}
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ go vet 检查通过$(COLOR_RESET)"

.PHONY: lint
lint: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 golint$(COLOR_RESET)"
	@if command -v $(GOLINT) >/dev/null 2>&1; then \
		echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOLINT) ./..."; \
		$(GOLINT) ./... || { \
			echo ""; \
			echo "$(COLOR_YELLOW)⚠ golint 发现一些问题$(COLOR_RESET)"; \
		}; \
		echo "$(COLOR_GREEN)✓ golint 检查完成$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ golint 未安装，跳过$(COLOR_RESET)"; \
		echo "安装命令: $(GO) install golang.org/x/lint/golint@latest"; \
	fi

.PHONY: staticcheck
staticcheck: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行 staticcheck$(COLOR_RESET)"
	@if command -v $(STATICCHECK) >/dev/null 2>&1; then \
		echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(STATICCHECK) ./..."; \
		$(STATICCHECK) ./... || { \
			echo ""; \
			echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
			echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
			echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
			echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(STATICCHECK) ./..."; \
			echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有包"; \
			echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
			exit 1; \
		}; \
		echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ staticcheck 检查通过$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ staticcheck 未安装，跳过$(COLOR_RESET)"; \
		echo "安装命令: $(GO) install honnef.co/go/tools/cmd/staticcheck@latest"; \
	fi

.PHONY: check
check: env-check deps
	@echo ""
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 运行所有静态检查$(COLOR_RESET)"
	@echo ""
	@FAILED=""; \
	\
	echo "$(COLOR_CYAN)$(COLOR_BOLD)--- 1/4: fmt ---$(COLOR_RESET)"; \
	echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOFMT) -l ."; \
	FMT_RESULT=$$($(GOFMT) -l . 2>&1); \
	if [ -n "$$FMT_RESULT" ]; then \
		echo "$(COLOR_YELLOW)⚠ 需要格式化的文件:$(COLOR_RESET)"; \
		echo "$$FMT_RESULT"; \
		echo ""; \
		echo "$(COLOR_YELLOW)提示:$(COLOR_RESET) 运行 'make fmt-fix' 自动修复格式问题"; \
		FAILED="$$FAILED fmt"; \
		echo ""; \
		echo "$(COLOR_RED)✗ fmt 检查失败$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_GREEN)✓ fmt 检查通过$(COLOR_RESET)"; \
	fi; \
	\
	echo ""; \
	echo "$(COLOR_CYAN)$(COLOR_BOLD)--- 2/4: vet ---$(COLOR_RESET)"; \
	echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOVET) ./..."; \
	VET_OUTPUT=$$($(GOVET) ./... 2>&1); \
	VET_EXIT=$$?; \
	if [ $$VET_EXIT -ne 0 ]; then \
		if [ -n "$$VET_OUTPUT" ]; then \
			echo "$$VET_OUTPUT"; \
		fi; \
		echo ""; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(GOVET) ./..."; \
		echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有包"; \
		echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
		FAILED="$$FAILED vet"; \
		echo ""; \
		echo "$(COLOR_RED)✗ vet 检查失败$(COLOR_RESET)"; \
	else \
		if [ -n "$$VET_OUTPUT" ]; then \
			echo "$$VET_OUTPUT"; \
		fi; \
		echo "$(COLOR_GREEN)✓ vet 检查通过$(COLOR_RESET)"; \
	fi; \
	\
	echo ""; \
	echo "$(COLOR_CYAN)$(COLOR_BOLD)--- 3/4: lint ---$(COLOR_RESET)"; \
	if command -v $(GOLINT) >/dev/null 2>&1; then \
		echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GOLINT) ./..."; \
		LINT_OUTPUT=$$($(GOLINT) ./... 2>&1); \
		LINT_EXIT=$$?; \
		if [ -n "$$LINT_OUTPUT" ]; then \
			echo "$$LINT_OUTPUT"; \
		fi; \
		if [ $$LINT_EXIT -ne 0 ]; then \
			echo ""; \
			echo "$(COLOR_YELLOW)⚠ golint 发现一些问题$(COLOR_RESET)"; \
		fi; \
		echo "$(COLOR_GREEN)✓ golint 检查完成$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_YELLOW)⚠ golint 未安装，跳过$(COLOR_RESET)"; \
		echo "安装命令: $(GO) install golang.org/x/lint/golint@latest"; \
	fi; \
	\
	echo ""; \
	echo "$(COLOR_CYAN)$(COLOR_BOLD)--- 4/4: staticcheck ---$(COLOR_RESET)"; \
	if command -v $(STATICCHECK) >/dev/null 2>&1; then \
		echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(STATICCHECK) ./..."; \
		STATICCHECK_OUTPUT=$$($(STATICCHECK) ./... 2>&1); \
		STATICCHECK_EXIT=$$?; \
		if [ $$STATICCHECK_EXIT -ne 0 ]; then \
			if [ -n "$$STATICCHECK_OUTPUT" ]; then \
				echo "$$STATICCHECK_OUTPUT"; \
			fi; \
			echo ""; \
			echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
			echo "$(COLOR_BOLD)$(COLOR_RED)  错误详情$(COLOR_RESET)"; \
			echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
			echo "$(COLOR_YELLOW)命令:$(COLOR_RESET) $(STATICCHECK) ./..."; \
			echo "$(COLOR_YELLOW)包名:$(COLOR_RESET) 所有包"; \
			echo "$(COLOR_BOLD)$(COLOR_RED)========================================$(COLOR_RESET)"; \
			FAILED="$$FAILED staticcheck"; \
			echo ""; \
			echo "$(COLOR_RED)✗ staticcheck 检查失败$(COLOR_RESET)"; \
		else \
			if [ -n "$$STATICCHECK_OUTPUT" ]; then \
				echo "$$STATICCHECK_OUTPUT"; \
			fi; \
			echo "$(COLOR_GREEN)✓ staticcheck 检查通过$(COLOR_RESET)"; \
		fi; \
	else \
		echo "$(COLOR_YELLOW)⚠ staticcheck 未安装，跳过$(COLOR_RESET)"; \
		echo "安装命令: $(GO) install honnef.co/go/tools/cmd/staticcheck@latest"; \
	fi; \
	\
	echo ""; \
	echo "$(COLOR_CYAN)$(COLOR_BOLD)=== 静态检查汇总 ===$(COLOR_RESET)"; \
	if [ -z "$$FAILED" ]; then \
		echo "$(COLOR_GREEN)$(COLOR_BOLD)✓ 所有静态检查通过$(COLOR_RESET)"; \
		exit 0; \
	else \
		echo "$(COLOR_RED)$(COLOR_BOLD)✗ 部分静态检查失败$(COLOR_RESET)"; \
		echo "$(COLOR_YELLOW)失败项:$$FAILED$(COLOR_RESET)"; \
		exit 1; \
	fi

.PHONY: verify
verify: check test
	@echo ""
	@echo "$(COLOR_GREEN)$(COLOR_BOLD)========================================"
	@echo "  ✓ 完整验证通过！"
	@echo "  所有静态检查和单元测试均已成功执行"
	@echo "========================================"
	@echo ""
	@echo "$(COLOR_CYAN)提示:$(COLOR_RESET)"
	@echo "  - 如需运行集成测试，请运行: make test-all"
	@echo "  - 如需生成覆盖率报告，请运行: make test-coverage"

.PHONY: clean
clean:
	@echo "$(COLOR_CYAN)$(COLOR_BOLD)==> 清理构建缓存和测试输出$(COLOR_RESET)"
	@echo "$(COLOR_CYAN)执行命令:$(COLOR_RESET) $(GO) clean -testcache"
	@$(GO) clean -testcache
	@rm -f coverage.out
	@echo "$(COLOR_GREEN)✓ 清理完成$(COLOR_RESET)"
