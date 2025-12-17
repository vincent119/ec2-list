package i18n

// Language 語言代碼
type Language string

const (
	// LangEN 英文
	LangEN Language = "en"
	// LangZhTW 正體中文（繁體）
	LangZhTW Language = "zh-TW"
	// LangZhCN 簡體中文
	LangZhCN Language = "zh-CN"
)

// ExcelHeaders 多語系 Excel 表頭
var ExcelHeaders = map[Language][]string{
	LangEN: {
		"Order Number",
		"Category",
		"*Supplier",
		"*Server Name",
		"Platform",
		"Server Type",
		"Server Code",
		"Department",
		"*Usage",
		"Currency",
		"Discount",
		"Hourly Rate",
		"*Bandwidth",
		"Price/MB",
		"*Bandwidth Type",
		"*OS",
		"*Configuration",
		"*Rent Start Date",
		"*Rent End Date",
		"*Region",
		"Remarks",
	},
	LangZhTW: {
		"單據編號",
		"三級科目",
		"*供應商",
		"*伺服器名稱",
		"購買平台",
		"伺服器類型",
		"伺服器編碼",
		"部門",
		"*用途",
		"幣種",
		"折扣",
		"小時費",
		"*頻寬[含單位]",
		"單價/MB",
		"*頻寬類型",
		"*作業系統",
		"*配置資訊",
		"*租用日期",
		"*到期日期",
		"*地區",
		"備註",
	},
	LangZhCN: {
		"单据编号",
		"三级科目",
		"*供应商",
		"*服务器名称",
		"购买平台",
		"服务器类型",
		"服务器编码",
		"部门",
		"*用途",
		"币种",
		"折扣",
		"小时费",
		"*带宽[含单位]",
		"单价/MB",
		"*带宽类型",
		"*操作系统",
		"*配置信息",
		"*租用日期",
		"*到期日期",
		"*地区",
		"备注",
	},
}

// Messages 多語系訊息
var Messages = map[Language]map[string]string{
	LangEN: {
		"config_not_found":     "⚠️ Config file not found, using defaults",
		"using_config":         "📄 Using config file: %s",
		"account_id":           "📋 Account ID: %s",
		"fetching_region":      "🔍 Fetching EC2 instances from region: %s...",
		"creating_client":      "Creating EC2 client for region: %s",
		"found_instances":      "   Found %d instances",
		"fetch_failed":         "⚠️ Failed to fetch instances from region %s: %v",
		"total_instances":      "\n📊 Total EC2 instances found: %d",
		"saved_to":             "✅ EC2 instance info saved to: %s",
		"load_config_failed":   "❌ Failed to load config: %v",
		"load_aws_failed":      "❌ Failed to load AWS config: %v",
		"get_account_failed":   "❌ Failed to get account ID: %v",
		"create_dir_failed":    "❌ Failed to create output directory: %v",
		"export_failed":        "❌ Failed to export Excel: %v",
		"get_spec_failed":      "⚠️ Failed to get instance spec: %s, error: %v",
		"get_price_failed":     "⚠️ Failed to get price: %s, error: %v",
		"price_not_found":      "❌ Price not found for %s in %s running %s",
	},
	LangZhTW: {
		"config_not_found":     "⚠️ 找不到配置檔案，使用預設值",
		"using_config":         "📄 使用配置檔案: %s",
		"account_id":           "📋 帳戶 ID: %s",
		"fetching_region":      "🔍 正在獲取區域 %s 的 EC2 執行個體...",
		"creating_client":      "正在為區域 %s 建立 EC2 客戶端",
		"found_instances":      "   找到 %d 個執行個體",
		"fetch_failed":         "⚠️ 獲取區域 %s 的執行個體失敗: %v",
		"total_instances":      "\n📊 總共找到 %d 個 EC2 執行個體",
		"saved_to":             "✅ EC2 執行個體資訊已儲存到: %s",
		"load_config_failed":   "❌ 無法載入配置檔案: %v",
		"load_aws_failed":      "❌ 無法載入 AWS 配置: %v",
		"get_account_failed":   "❌ 無法獲取帳戶 ID: %v",
		"create_dir_failed":    "❌ 無法建立輸出目錄: %v",
		"export_failed":        "❌ 匯出 Excel 失敗: %v",
		"get_spec_failed":      "⚠️ 無法獲取執行個體類型資訊: %s，錯誤：%v",
		"get_price_failed":     "⚠️ 無法獲取價格: %s，錯誤：%v",
		"price_not_found":      "❌ 找不到 %s 在 %s 執行 %s 的價格",
	},
	LangZhCN: {
		"config_not_found":     "⚠️ 配置文件未找到，使用默认值",
		"using_config":         "📄 使用配置文件: %s",
		"account_id":           "📋 账户 ID: %s",
		"fetching_region":      "🔍 正在获取区域 %s 的 EC2 实例...",
		"creating_client":      "正在为区域 %s 创建 EC2 客户端",
		"found_instances":      "   找到 %d 个实例",
		"fetch_failed":         "⚠️ 获取区域 %s 的实例失败: %v",
		"total_instances":      "\n📊 总共找到 %d 个 EC2 实例",
		"saved_to":             "✅ EC2 实例信息已保存到: %s",
		"load_config_failed":   "❌ 无法加载配置文件: %v",
		"load_aws_failed":      "❌ 无法加载 AWS 配置: %v",
		"get_account_failed":   "❌ 无法获取账户 ID: %v",
		"create_dir_failed":    "❌ 无法创建输出目录: %v",
		"export_failed":        "❌ 导出 Excel 失败: %v",
		"get_spec_failed":      "⚠️ 无法获取实例类型信息: %s，错误：%v",
		"get_price_failed":     "⚠️ 无法获取价格: %s，错误：%v",
		"price_not_found":      "❌ 找不到 %s 在 %s 运行 %s 的价格",
	},
}

// GetHeaders 根據語言代碼獲取表頭
func GetHeaders(lang string) []string {
	l := Language(lang)
	if headers, ok := ExcelHeaders[l]; ok {
		return headers
	}
	return ExcelHeaders[LangZhCN]
}

// GetMessage 根據語言代碼獲取訊息
func GetMessage(lang, key string) string {
	l := Language(lang)
	if msgs, ok := Messages[l]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	// fallback to zh-CN
	if msgs, ok := Messages[LangZhCN]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	return key
}

// GetSupportedLanguages 獲取支援的語言列表
func GetSupportedLanguages() []Language {
	return []Language{LangEN, LangZhTW, LangZhCN}
}

// IsValidLanguage 檢查語言代碼是否有效
func IsValidLanguage(lang string) bool {
	l := Language(lang)
	_, ok := ExcelHeaders[l]
	return ok
}
