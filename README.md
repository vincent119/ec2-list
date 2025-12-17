# EC2 List

AWS EC2 實例資訊匯出工具，將多區域的 EC2 實例資訊匯出至 Excel 檔案。

## 功能

- 🔍 查詢多個 AWS 區域的 EC2 實例
- 💰 自動獲取實例每小時價格（透過 AWS Pricing API）
- 📊 匯出至 Excel 格式（含表頭樣式）
- ⚙️ 支援 YAML 配置檔案自訂設定

## 系統需求

- Go 1.21+
- AWS CLI 已配置認證（或設定環境變數）

## 快速開始

### 1. 複製配置檔案

```bash
cp config.sample.yaml config.yaml
```

### 2. 編輯配置

根據需求修改 `config.yaml` 中的設定。

### 3. 設定 AWS 認證

確保已設定 AWS 認證，可透過以下方式之一：

```bash
# 方式一：使用 AWS CLI 配置
aws configure

# 方式二：設定環境變數
export AWS_ACCESS_KEY_ID=your_access_key
export AWS_SECRET_ACCESS_KEY=your_secret_key
export AWS_REGION=ap-east-1
```

### 4. 編譯並執行

```bash
# 編譯
make build

# 執行
make run
# 或
./bin/ec2-list
```

## 編譯

### macOS

```bash
# 編譯當前架構
make build

# 編譯 Intel + Apple Silicon
make build-mac
```

產出檔案：

```bash
  bin/ec2-list-darwin-amd64 (Intel)
```

```bash
  bin/ec2-list-darwin-arm64 (Apple Silicon)
```

> ⚠️ **macOS 安全性提示**：首次執行可能會被 Gatekeeper 阻擋，請執行以下指令解除：
>
> ```bash
> # 移除隔離屬性
> xattr -d com.apple.quarantine ./bin/ec2-list-darwin-arm64
> # 或 Intel 版本
> xattr -d com.apple.quarantine ./bin/ec2-list-darwin-amd64
> ```
>

### Windows

```bash
make build-windows
```

產出檔案：

- `bin/ec2-list-windows-amd64.exe`

### Linux

```bash
make build-linux
```

產出檔案：

- `bin/ec2-list-linux-amd64`

### 編譯所有平台

```bash
make build-all
```

## 配置說明

`config.yaml` 配置項目：

| 區塊 | 設定項 | 說明 |
|------|--------|------|
| `settings` | `currency` | 幣種（預設：USD） |
| | `discount` | 折扣（預設：15%） |
| | `supplier` | 供應商名稱 |
| | `category` | 三級科目 |
| | `org` | 組織/部門代號 |
| `excel` | `output_dir` | Excel 輸出目錄 |
| | `filename_prefix` | 自訂檔名前綴 |
| `region_mapping` | | 區域代碼 → 城市名稱對照 |
| `aws_region_full_name` | | 區域代碼 → AWS 全名對照（價格查詢用） |
| `regions` | | 要查詢的區域列表 |

## 輸出格式

Excel 檔案命名格式：`{org}{account_id}-{datetime}.xlsx`

例如：`wxx00000xx-202512171539.xlsx`

## 專案結構

```bash
.
├── cmd/
│   └── main.go              # 主程式入口
├── internal/
│   ├── config/
│   │   └── config.go        # 配置載入模組
│   └── ec2service/
│       ├── service.go       # AWS EC2 服務
│       └── excel.go         # Excel 匯出
├── out/                     # Excel 輸出目錄
├── config.yaml              # 配置檔案
├── config.sample.yaml       # 配置範例
├── Makefile                 # Make 指令
└── README.md
```

## Makefile 指令

```bash
make help      # 顯示所有可用指令
make build     # 編譯當前平台
make build-mac # 編譯 macOS 版本
make build-windows # 編譯 Windows 版本
make build-all # 編譯所有平台
make run       # 編譯並執行
make test      # 執行測試
make lint      # 執行靜態分析
make tidy      # 整理依賴
make clean     # 清理編譯產物
```

## License

MIT
