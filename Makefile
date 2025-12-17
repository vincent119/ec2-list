.PHONY: all build build-mac build-windows clean run test lint tidy help

# 應用程式名稱
APP_NAME := ec2-list
# 輸出目錄
BIN_DIR := bin
# 原始碼入口
CMD_DIR := ./cmd/...

# 預設目標
all: build

## build: 編譯當前平台的執行檔
build:
	@echo "🔨 編譯 $(APP_NAME)..."
	go build -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)
	@echo "✅ 編譯完成: $(BIN_DIR)/$(APP_NAME)"

## build-mac: 編譯 macOS 版本 (Intel + Apple Silicon)
build-mac:
	@echo "🍎 編譯 macOS Intel..."
	GOOS=darwin GOARCH=amd64 go build -o $(BIN_DIR)/$(APP_NAME)-darwin-amd64 $(CMD_DIR)
	@echo "🍎 編譯 macOS Apple Silicon..."
	GOOS=darwin GOARCH=arm64 go build -o $(BIN_DIR)/$(APP_NAME)-darwin-arm64 $(CMD_DIR)
	@echo "✅ macOS 編譯完成"

## build-windows: 編譯 Windows 版本
build-windows:
	@echo "🪟 編譯 Windows x64..."
	GOOS=windows GOARCH=amd64 go build -o $(BIN_DIR)/$(APP_NAME)-windows-amd64.exe $(CMD_DIR)
	@echo "✅ Windows 編譯完成"

## build-linux: 編譯 Linux 版本
build-linux:
	@echo "🐧 編譯 Linux x64..."
	GOOS=linux GOARCH=amd64 go build -o $(BIN_DIR)/$(APP_NAME)-linux-amd64 $(CMD_DIR)
	@echo "✅ Linux 編譯完成"

## build-all: 編譯所有平台
build-all: build-mac build-windows build-linux
	@echo "🎉 所有平台編譯完成"

## run: 執行程式
run: build
	@echo "🚀 執行 $(APP_NAME)..."
	./$(BIN_DIR)/$(APP_NAME)

## test: 執行測試
test:
	@echo "🧪 執行測試..."
	go test -v ./...

## lint: 執行靜態分析
lint:
	@echo "🔍 執行 golangci-lint..."
	golangci-lint run

## tidy: 整理模組依賴
tidy:
	@echo "📦 整理依賴..."
	go mod tidy

## fmt: 格式化程式碼
fmt:
	@echo "🎨 格式化程式碼..."
	go fmt ./...

## vet: 執行 go vet
vet:
	@echo "🔬 執行 go vet..."
	go vet ./...

## clean: 清理編譯產物
clean:
	@echo "🧹 清理編譯產物..."
	rm -rf $(BIN_DIR)
	rm -rf out/*.xlsx
	@echo "✅ 清理完成"

## help: 顯示說明
help:
	@echo "📖 可用指令："
	@echo ""
	@grep -E '^## ' Makefile | sed 's/## /  /'
