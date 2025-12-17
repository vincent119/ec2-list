---
trigger: always_on
---

# Golang 開發規則與提示詞

## 專案結構規範

遵循標準 Go 專案佈局：
- 回覆我一率使用中文
- 回覆我開頭稱呼我”兄弟“
- `cmd/` - 主要應用程式入口點
- `internal/` - 私有應用程式和函式庫程式碼
- `pkg/` - 可被外部應用程式使用的函式庫程式碼
- `api/` - API 定義檔案（OpenAPI/Swagger、Protocol Buffers 等）
- `web/` - Web 應用程式相關元件
- `configs/` - 設定檔範本或預設設定
- `scripts/` - 建置、安裝、分析等腳本
- `test/` - 額外的外部測試應用程式和測試資料

## 程式碼風格規範

### 命名規則
- 使用 **駝峰式命名法** (CamelCase)
- 匯出的名稱首字母大寫，私有名稱首字母小寫
- 介面名稱通常以 `-er` 結尾（如 `Reader`, `Writer`, `Handler`）
- 套件名稱使用小寫單字，避免底線和混合大小寫
- 常數使用全大寫加底線（如 `MAX_RETRY_COUNT`）

### 錯誤處理
```go
// ✅ 正確：明確處理錯誤
result, err := someFunction()
if err != nil {
    return fmt.Errorf("someFunction failed: %w", err)
}

// ❌ 錯誤：忽略錯誤
result, _ := someFunction()
```

### 函式設計
- 函式應該簡短且專注於單一任務
- 參數數量盡量控制在 3-4 個以內
- 使用具名回傳值提高可讀性
- Context 應該作為第一個參數

```go
// ✅ 正確
func ProcessData(ctx context.Context, data []byte, opts ...Option) (Result, error)

// ❌ 錯誤
func ProcessData(data []byte, timeout int, retries int, debug bool, ctx context.Context)
```

## 常用指令

### 建置與執行
```bash
# 編譯專案
// turbo
go build -o bin/app ./cmd/...

# 執行程式
// turbo
go run ./cmd/main.go

# 交叉編譯
GOOS=linux GOARCH=amd64 go build -o bin/app-linux ./cmd/...
```

### 測試
```bash
# 執行所有測試
// turbo
go test ./...

# 執行測試並顯示覆蓋率
// turbo
go test -cover ./...

# 產生覆蓋率報告
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# 執行特定測試
go test -run TestFunctionName ./path/to/package
```

### 程式碼品質
```bash
# 格式化程式碼
// turbo
go fmt ./...

# 靜態分析
// turbo
go vet ./...

# 使用 golangci-lint（推薦）
// turbo
golangci-lint run

# 整理模組依賴
// turbo
go mod tidy
```

## 依賴管理

```bash
# 初始化模組
go mod init module-name

# 新增依賴
go get github.com/package/name@version

# 更新所有依賴
go get -u ./...

# 清理未使用的依賴
// turbo
go mod tidy
```

## 常用套件推薦

### Web 框架
- `net/http` - 標準庫，適合簡單 API
- `github.com/gin-gonic/gin` - 高效能 Web 框架
- `github.com/labstack/echo` - 簡潔的 Web 框架
- `github.com/gofiber/fiber` - Express 風格的框架

### 資料庫
- `database/sql` - 標準 SQL 介面
- `github.com/jmoiron/sqlx` - SQL 擴充
- `gorm.io/gorm` - ORM 框架

### 工具類
- `github.com/spf13/cobra` - CLI 框架
- `github.com/spf13/viper` - 設定管理
- `go.uber.org/zap` - 高效能日誌

## 進階提示

### 並發模式
```go
// 使用 errgroup 管理 goroutine
g, ctx := errgroup.WithContext(ctx)
for _, item := range items {
    item := item // 重要：建立新變數
    g.Go(func() error {
        return processItem(ctx, item)
    })
}
if err := g.Wait(); err != nil {
    return err
}
```

### 資源管理
```go
// 使用 defer 確保資源釋放
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()
```

### 介面設計原則
- 接受介面，回傳結構體
- 保持介面小巧（1-3 個方法）
- 在使用端定義介面，而非實作端

```go
// ✅ 好的介面設計
type Reader interface {
    Read(p []byte) (n int, err error)
}

// ❌ 過大的介面
type DoEverything interface {
    Read(p []byte) (n int, err error)
    Write(p []byte) (n int, err error)
    Close() error
    Seek(offset int64, whence int) (int64, error)
    // ... 更多方法
}
```

## Linter 設定建議

在專案根目錄建立 `.golangci.yml`：
```yaml
run:
  timeout: 5m

linters:
  enable:
    - gofmt
    - govet
    - errcheck
    - staticcheck
    - gosimple
    - ineffassign
    - unused
    - misspell

linters-settings:
  errcheck:
    check-blank: true
```
