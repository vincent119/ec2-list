package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"

	appconfig "ec2-list/internal/config"
	"ec2-list/internal/ec2service"
	"ec2-list/internal/i18n"
)

func main() {
	ctx := context.Background()

	// 載入應用程式配置
	appCfg, err := appconfig.Load("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 獲取語言設定
	lang := appCfg.Excel.Language

	// 組織名稱（從配置讀取）
	org := appCfg.Settings.Org

	// 輸出目錄（從配置讀取）
	outputDir := appCfg.Excel.OutputDir

	// 要查詢的區域列表（從配置讀取）
	regionNames := appCfg.Regions

	// 加載 AWS 配置
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, i18n.GetMessage(lang, "load_aws_failed")+"\n", err)
		os.Exit(1)
	}

	// 創建服務實例
	svc := ec2service.NewService(cfg, appCfg)

	// 獲取帳戶 ID
	accountID, err := svc.GetAccountID(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, i18n.GetMessage(lang, "get_account_failed")+"\n", err)
		os.Exit(1)
	}
	fmt.Printf(i18n.GetMessage(lang, "account_id")+"\n", accountID)

	// 收集所有區域的實例信息
	var allInstances []ec2service.InstanceInfo

	for _, region := range regionNames {
		fmt.Printf(i18n.GetMessage(lang, "fetching_region")+"\n", region)

		instances, err := svc.GetEC2Info(ctx, region, org, lang)
		if err != nil {
			fmt.Fprintf(os.Stderr, i18n.GetMessage(lang, "fetch_failed")+"\n", region, err)
			continue
		}

		fmt.Printf(i18n.GetMessage(lang, "found_instances")+"\n", len(instances))
		allInstances = append(allInstances, instances...)
	}

	fmt.Printf(i18n.GetMessage(lang, "total_instances")+"\n", len(allInstances))

	// 確保輸出目錄存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, i18n.GetMessage(lang, "create_dir_failed")+"\n", err)
		os.Exit(1)
	}

	// 生成日期時間字串（格式: YYYYMMDDHHmm）
	datetime := time.Now().Format("200601021504")

	// 生成輸出文件名（使用配置）
	filename := filepath.Join(outputDir, appCfg.GenerateFilename(accountID, datetime))

	// 導出到 Excel（使用配置中的語言）
	if err := ec2service.ExportToExcel(allInstances, filename, lang); err != nil {
		fmt.Fprintf(os.Stderr, i18n.GetMessage(lang, "export_failed")+"\n", err)
		os.Exit(1)
	}

	fmt.Printf(i18n.GetMessage(lang, "saved_to")+"\n", filename)
}
