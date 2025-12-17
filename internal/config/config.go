package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 應用程式配置結構
type Config struct {
	Settings           Settings          `mapstructure:"settings"`
	Excel              ExcelConfig       `mapstructure:"excel"`
	RegionMapping      map[string]string `mapstructure:"region_mapping"`
	AWSRegionFullName  map[string]string `mapstructure:"aws_region_full_name"`
	Regions            []string          `mapstructure:"regions"`
}

// Settings 基本設定
type Settings struct {
	Currency  string `mapstructure:"currency"`
	Discount  string `mapstructure:"discount"`
	Supplier  string `mapstructure:"supplier"`
	Category  string `mapstructure:"category"`
	Org       string `mapstructure:"org"`
}

// ExcelConfig Excel 輸出設定
type ExcelConfig struct {
	OutputDir      string `mapstructure:"output_dir"`
	FilenamePrefix string `mapstructure:"filename_prefix"`
	Language       string `mapstructure:"language"`
}

// 全域配置實例
var cfg *Config

// Load 從配置檔案載入配置
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// 設定配置檔案
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./configs")
	}

	// 設定預設值
	setDefaults(v)

	// 讀取配置檔案
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			fmt.Println("⚠️ 配置檔案未找到，使用預設值")
		} else {
			return nil, fmt.Errorf("讀取配置檔案失敗: %w", err)
		}
	} else {
		fmt.Printf("📄 使用配置檔案: %s\n", v.ConfigFileUsed())
	}

	// 解析配置
	cfg = &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("解析配置失敗: %w", err)
	}

	return cfg, nil
}

// Get 獲取當前配置
func Get() *Config {
	if cfg == nil {
		cfg = &Config{}
		setDefaultConfig(cfg)
	}
	return cfg
}

// setDefaults 設定 viper 預設值
func setDefaults(v *viper.Viper) {
	v.SetDefault("settings.currency", "USD")
	v.SetDefault("settings.discount", "15%")
	v.SetDefault("settings.supplier", "华讯网络")
	v.SetDefault("settings.category", "网站机房维护费")
	v.SetDefault("settings.org", "IM")

	v.SetDefault("excel.output_dir", "./out")
	v.SetDefault("excel.filename_prefix", "")
	v.SetDefault("excel.language", "zh-CN")

	v.SetDefault("regions", []string{
		"ap-east-1",
		"ap-northeast-2",
		"ap-southeast-1",
		"ap-northeast-1",
	})
}

// setDefaultConfig 設定預設配置
func setDefaultConfig(c *Config) {
	c.Settings = Settings{
		Currency:  "USD",
		Discount:  "15%",
		Supplier:  "华讯网络",
		Category:  "网站机房维护费",
		Org:       "IM",
	}

	c.Excel = ExcelConfig{
		OutputDir:      "./out",
		FilenamePrefix: "",
		Language:       "zh-CN",
	}

	c.RegionMapping = map[string]string{
		"ap-east-1":      "Hong Kong",
		"ap-southeast-1": "Singapore",
		"ap-northeast-1": "Tokyo",
		"ap-northeast-2": "Seoul",
		"ap-northeast-3": "Osaka",
	}

	c.AWSRegionFullName = map[string]string{
		"us-east-1":      "US East (N. Virginia)",
		"us-west-1":      "US West (N. California)",
		"us-west-2":      "US West (Oregon)",
		"ap-east-1":      "Asia Pacific (Hong Kong)",
		"ap-southeast-1": "Asia Pacific (Singapore)",
		"ap-southeast-2": "Asia Pacific (Sydney)",
		"ap-northeast-1": "Asia Pacific (Tokyo)",
		"ap-northeast-2": "Asia Pacific (Seoul)",
		"ap-northeast-3": "Asia Pacific (Osaka)",
		"eu-west-1":      "EU (Ireland)",
		"eu-central-1":   "EU (Frankfurt)",
	}

	c.Regions = []string{
		"ap-east-1",
		"ap-northeast-2",
		"ap-southeast-1",
		"ap-northeast-1",
	}
}

// GetRegionName 根據區域代碼獲取城市名稱
func (c *Config) GetRegionName(region string) string {
	if name, ok := c.RegionMapping[region]; ok {
		return name
	}
	return region
}

// GetAWSRegionFullName 根據區域代碼獲取 AWS 區域全名
func (c *Config) GetAWSRegionFullName(region string) string {
	if name, ok := c.AWSRegionFullName[region]; ok {
		return name
	}
	return region
}

// GenerateFilename 生成 Excel 檔案名稱（含日期）
func (c *Config) GenerateFilename(accountID, datetime string) string {
	prefix := c.Excel.FilenamePrefix
	if prefix == "" {
		prefix = c.Settings.Org + accountID
	}

	// 移除可能的路徑分隔符
	prefix = strings.ReplaceAll(prefix, "/", "")
	prefix = strings.ReplaceAll(prefix, "\\", "")

	return fmt.Sprintf("%s-%s.xlsx", prefix, datetime)
}
