MAKEFILE_DIR := $(dir $(abspath $(lastword $(MAKEFILE_LIST))))

.PHONY: help
help: ## 显示帮助信息
	@echo "可用命令："
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

.PHONY: run
run: ## 运行服务
	go run cmd/server/main.go

.PHONY: build
build: ## 编译项目
	mkdir -p bin
	go build -o bin/server cmd/server/main.go

.PHONY: test
test: ## 运行测试
	go test -v ./...

.PHONY: tidy
tidy: ## 整理依赖
	go mod tidy

.PHONY: fmt
fmt: ## 格式化代码
	go fmt ./...

.PHONY: vet
vet: ## 代码静态检查
	go vet ./...

.PHONY: clean
clean: ## 清理构建产物
	rm -rf bin/

.PHONY: dev
dev: tidy fmt vet ## 开发前准备（整理依赖、格式化、检查）
	@echo "开发环境准备完成"
