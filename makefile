# ============================================================
# GBase8s Go Driver — Makefile
# Copyright (c) 2025-present 南大通用数据技术股份有限公司 (GBase)
# ============================================================

# ---------- 变量定义 ----------
BINARY_NAME    := gbase8s
MODULE         := $(shell go list -m)
GO             := go
GOFLAGS        :=
BUILD_DIR      := ./build
COVERAGE_DIR   := ./coverage
COVERAGE_OUT   := $(COVERAGE_DIR)/coverage.out
COVERAGE_HTML  := $(COVERAGE_DIR)/coverage.html

# 集成测试环境变量（可在命令行覆盖，例如 make test-integration GBASE_DSN=gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9088/c11?GBASEDBTSERVER=G363_3X2_1_783c8d&PROTOCOL=onsoctcp&timeout=30s&gbug=false）
GBASE_DSN   ?=
# 版本信息（优先从 git tag 读取）
VERSION        := $(shell git describe --tags --always --dirty 2>/dev/null || echo "v0.0.0-dev")
COMMIT         := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME     := $(shell date '+%Y-%m-%d %H:%M:%S')

# Go 编译 ldflags
LDFLAGS := -X '$(MODULE)/version.Version=$(VERSION)' \
           -X '$(MODULE)/version.Commit=$(COMMIT)'   \
           -X '$(MODULE)/version.BuildTime=$(BUILD_TIME)'

# 颜色输出
GREEN  := \033[0;32m
YELLOW := \033[0;33m
RED    := \033[0;31m
RESET  := \033[0m

# ---------- 默认目标 ----------
.DEFAULT_GOAL := help

.PHONY: help
help: ## 显示帮助信息
	@echo ""
	@echo "  GBase8s Go Driver - 可用命令"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ \
		{ printf "  $(GREEN)%-28s$(RESET) %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@echo ""

# ---------- 开发 ----------
.PHONY: build
build: ## 编译驱动
	@echo "$(GREEN)► 编译中...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY_NAME) ./...
	@echo "$(GREEN)✔ 编译完成 → $(BUILD_DIR)/$(BINARY_NAME)$(RESET)"


.PHONY: fmt
fmt: ## 格式化代码
	@echo "$(GREEN)► 格式化代码...$(RESET)"
	$(GO) fmt ./...
	@echo "$(GREEN)✔ 格式化完成$(RESET)"

.PHONY: vet
vet: ## 静态分析
	@echo "$(GREEN)► 静态分析...$(RESET)"
	$(GO) vet ./...
	@echo "$(GREEN)✔ 静态分析通过$(RESET)"

.PHONY: lint
lint: ## 代码风格检查（需安装 golangci-lint）
	@which golangci-lint > /dev/null 2>&1 || \
		{ echo "$(RED)✘ 未找到 golangci-lint，请先安装$(RESET)"; exit 1; }
	@echo "$(GREEN)► 代码风格检查...$(RESET)"
	golangci-lint run ./...
	@echo "$(GREEN)✔ 风格检查通过$(RESET)"

.PHONY: tidy
tidy: ## 整理依赖（go mod tidy）
	@echo "$(GREEN)► 整理依赖...$(RESET)"
	$(GO) mod tidy
	@echo "$(GREEN)✔ 依赖整理完成$(RESET)"

# ---------- 测试（单元） ----------
.PHONY: test
test: ## 运行单元测试
	@echo "$(GREEN)► 运行单元测试...$(RESET)"
	$(GO) test $(GOFLAGS) ./...
	@echo "$(GREEN)✔ 单元测试完成$(RESET)"

.PHONY: test-v
test-v: ## 运行单元测试（详细输出）
	@echo "$(GREEN)► 运行单元测试（详细）...$(RESET)"
	$(GO) test -v $(GOFLAGS) ./...

.PHONY: test-run
test-run: ## 运行指定测试，用法: make test-run T=TestXxx
	@echo "$(GREEN)► 运行测试: $(T)$(RESET)"
	$(GO) test -v -run $(T) ./...

.PHONY: test-race
test-race: ## 竞态检测（单元）
	@echo "$(YELLOW)► 竞态检测测试...$(RESET)"
	$(GO) test -race $(GOFLAGS) ./...
	@echo "$(GREEN)✔ 竞态检测完成$(RESET)"

.PHONY: test-short
test-short: ## 运行短测试（跳过耗时用例）
	$(GO) test -short $(GOFLAGS) ./...

.PHONY: bench
bench: ## 运行基准测试
	@echo "$(YELLOW)► 基准测试...$(RESET)"
	$(GO) test -bench=. -benchmem $(GOFLAGS) ./...

# ---------- 测试（集成） ----------
# 用法示例：
#   make test-integration GBASE_DSN=gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9088/c11?GBASEDBTSERVER=G363_3X2_1_783c8d&PROTOCOL=onsoctcp&timeout=30s&gbug=false
#   或提前 export 环境变量后直接 make test-integration
.PHONY: test-integration
test-integration: ## 运行集成测试（需设置 GBASE_* 环境变量）
	@echo "$(GREEN)► 运行集成测试...$(RESET)"
	GBASE_DSN=$(GBASE_DSN) \
	$(GO) test -tags integration -v $(GOFLAGS) ./...
	@echo "$(GREEN)✔ 集成测试完成$(RESET)"
.PHONY: test-integration-race
test-integration-race: ## 集成测试 + 竞态检测
	@echo "$(YELLOW)► 集成测试（竞态检测）...$(RESET)"
	GBASE_DSN=$(GBASE_DSN) \
	$(GO) test -tags integration -race $(GOFLAGS) ./...
	@echo "$(GREEN)✔ 集成竞态检测完成$(RESET)"

# ---------- 覆盖率 ----------
.PHONY: cover
cover: ## 单元测试覆盖率报告
	@echo "$(GREEN)► 生成覆盖率报告（单元）...$(RESET)"
	@mkdir -p $(COVERAGE_DIR)
	$(GO) test -coverprofile=$(COVERAGE_OUT) -covermode=atomic ./...
	$(GO) tool cover -func=$(COVERAGE_OUT)
	@echo "$(GREEN)✔ 覆盖率报告 → $(COVERAGE_OUT)$(RESET)"


.PHONY: cover-integration
cover-integration: ## 单元 + 集成测试覆盖率报告（需设置 GBASE_* 环境变量） #注意 trace export SQLIDEBUG=2:./
	@echo "$(GREEN)► 生成覆盖率报告（单元 + 集成）...$(RESET)"
	@mkdir -p $(COVERAGE_DIR)
	GBASE_DSN=$(GBASE_DSN) \
	$(GO) test -tags integration -coverprofile=$(COVERAGE_OUT) -covermode=atomic -coverpkg=./... ./...
	$(GO) tool cover -func=$(COVERAGE_OUT)
	@echo "$(GREEN)✔ 覆盖率报告 → $(COVERAGE_OUT)$(RESET)"

.PHONY: cover-html
cover-html: cover ## 打开单元测试覆盖率 HTML 报告
	$(GO) tool cover -html=$(COVERAGE_OUT) -o $(COVERAGE_HTML)
	@echo "$(GREEN)✔ HTML 报告 → $(COVERAGE_HTML)$(RESET)"
	@open $(COVERAGE_HTML) 2>/dev/null || xdg-open $(COVERAGE_HTML) 2>/dev/null || \
		echo "$(YELLOW)请手动打开: $(COVERAGE_HTML)$(RESET)"

.PHONY: cover-integration-html
cover-integration-html: cover-integration ## 打开单元 + 集成覆盖率 HTML 报告
	$(GO) tool cover -html=$(COVERAGE_OUT) -o $(COVERAGE_HTML)
	@echo "$(GREEN)✔ HTML 报告 → $(COVERAGE_HTML)$(RESET)"
	@open $(COVERAGE_HTML) 2>/dev/null || xdg-open $(COVERAGE_HTML) 2>/dev/null || \
		echo "$(YELLOW)请手动打开: $(COVERAGE_HTML)$(RESET)"


# ---------- 测试报告 ----------
.PHONY: test-report
test-report: ## 测试报告（统计 + 详情 + 覆盖率）
	@echo "$(GREEN)► 生成测试报告...$(RESET)"
	@mkdir -p $(COVERAGE_DIR)
	@$(GO) test -json -coverprofile=$(COVERAGE_OUT) -covermode=atomic ./... 2>&1 | awk \
	  'BEGIN { print "──────────────── 测试统计 ────────────────" } \
	   /"Action":"pass"/ && /"Test":/ { pass++; tests[pass] = "  ✔ " } \
	   /"Action":"fail"/ && /"Test":/ { fail++ } \
	   END { \
	     print "用例总数: " pass+fail; \
	     print "✔ 通过:   " pass+0; \
	     print "✘ 失败:   " fail+0; \
	   }'
	@echo ""
	@echo "──────────────── 测试详情 ────────────────"
	@$(GO) test -json ./... 2>&1 | awk \
	  '/"Action":"pass"/ && /"Test":/ { \
	     line = $$0; gsub(/.*"Test":"/, "", line); gsub(/".*/, "", line); \
	     printf "  ✔ %s\n", line; \
	   } \
	   /"Action":"fail"/ && /"Test":/ { \
	     line = $$0; gsub(/.*"Test":"/, "", line); gsub(/".*/, "", line); \
	     printf "  ✘ %s\n", line; \
	   }'
	@echo ""
	@echo "──────────────── 代码覆盖率 ────────────────"
	@$(GO) tool cover -func=$(COVERAGE_OUT) | awk \
	  '/^total:/ { total = $$3; next } \
	   { \
	     n = split($$1, a, "/"); file = a[n-1]"/"a[n]; \
	     gsub(/:.*/, "", file); \
	     val = $$3; gsub(/%/, "", val); \
	     sum[file] += val; cnt[file]++; \
	   } \
	   END { \
	     print "整体覆盖率: " total; \
	     print ""; \
	     for (f in sum) printf "  %-40s %.1f%%\n", f, sum[f]/cnt[f]; \
	   }'
	@echo "$(GREEN)✔ 报告完成$(RESET)"


# ---------- 检查 ----------
.PHONY: check
check: fmt vet test ## 一键检查（格式化 + 静态分析 + 单元测试）
	@echo "$(GREEN)✔ 全部检查通过$(RESET)"

.PHONY: check-all
check-all: fmt vet lint test-race cover ## 完整检查（含 lint + 竞态 + 覆盖率）
	@echo "$(GREEN)✔ 完整检查通过$(RESET)"
.PHONY: check-integration
check-integration: fmt vet test-integration-race cover-integration ## 含集成测试的完整检查
	@echo "$(GREEN)✔ 集成完整检查通过$(RESET)"

# ---------- 构建 ----------
.PHONY: build-linux
build-linux: ## 交叉编译 Linux amd64
	@echo "$(GREEN)► 编译 Linux amd64...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build -ldflags "$(LDFLAGS)" \
		-o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./...
	@echo "$(GREEN)✔ → $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64$(RESET)"

.PHONY: build-windows
build-windows: ## 交叉编译 Windows amd64
	@echo "$(GREEN)► 编译 Windows amd64...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 $(GO) build -ldflags "$(LDFLAGS)" \
		-o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./...
	@echo "$(GREEN)✔ → $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe$(RESET)"

.PHONY: build-all
build-all: build-linux build-windows ## 编译所有平台

# ---------- 版本 ----------
.PHONY: version
version: ## 显示当前版本信息
	@echo "  版本:     $(VERSION)"
	@echo "  提交:     $(COMMIT)"
	@echo "  构建时间: $(BUILD_TIME)"
	@echo "  Go 版本:  $(shell go version)"

# ---------- 清理 ----------
.PHONY: clean
clean: ## 清理构建产物
	@echo "$(YELLOW)► 清理...$(RESET)"
	@rm -rf $(BUILD_DIR) $(COVERAGE_DIR)
	$(GO) clean ./...
	@echo "$(GREEN)✔ 清理完成$(RESET)"


# ============================================================
# 快速参考
# ============================================================
 
# make help                        # 查看所有命令
 
# # 开发
# make fmt                         # 格式化代码
# make vet                         # 静态分析
# make tidy                        # 整理依赖
 
# # 测试（单元）
# make test                        # 运行单元测试
# make test-v                      # 详细输出
# make test-run T=TestLastInsertId # 运行指定测试
# make test-race                   # 竞态检测
# make bench                       # 基准测试
 
# # 测试（集成）—— 需要设置 GBASE_* 环境变量
# make test-integration            # 运行集成测试
# make test-integration-race       # 集成测试 + 竞态检测
 
# # 覆盖率
# make cover                       # 单元测试覆盖率（终端）
# make cover-html                  # 单元测试覆盖率（浏览器）
# make cover-integration           # 单元 + 集成覆盖率（终端）
# make cover-integration GBASE_DSN='gbase8s://gbasedbt:gbasedbt123@192.168.139.83:9088/c11?GBASEDBTSERVER=G363_3X2_1_783c8d&PROTOCOL=onsoctcp&timeout=30s&gbug=false&DBDATE=Y4MD-&ParseTime=true'
# make cover-integration-html      # 单元 + 集成覆盖率（浏览器）
 
# # 一键检查
# make check                       # fmt + vet + test
# make check-all                   # fmt + vet + lint + race + cover
# make check-integration           # fmt + vet + 集成竞态 + 合并覆盖率
 
# # 构建
# make build                       # 本平台
# make build-linux                 # Linux amd64
# make build-all                   # 所有平台
 
# # 其他
# make version                     # 查看版本
# make clean                       # 清理产物