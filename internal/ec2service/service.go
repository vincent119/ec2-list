package ec2service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"

	"ec2-list/internal/config"
	"ec2-list/internal/i18n"
)

// InstanceInfo 代表 EC2 實例的資訊結構
type InstanceInfo struct {
	OrderNumber     string  // 單據編號
	Category        string  // 三級科目
	Supplier        string  // 供應商
	ServerName      string  // 服務器名稱
	Platform        string  // 購買平台
	ServerType      string  // 服務器類型
	ServerCode      string  // 服務器編碼
	Department      string  // 部門
	Usage           string  // 用途
	Currency        string  // 幣種
	Discount        string  // 折扣
	HourlyRate      float64 // 小時費
	Bandwidth       string  // 帶寬
	PricePerMB      string  // 單價/MB
	BandwidthType   string  // 帶寬類型
	OperatingSystem string  // 操作系統
	Configuration   string  // 配置信息
	RentStartDate   string  // 租用日期
	RentEndDate     string  // 到期日期
	Region          string  // 地區
	Remarks         string  // 備注
}

// Service 封裝 AWS 操作
type Service struct {
	cfg    aws.Config
	appCfg *config.Config
}

// NewService 創建新的 Service 實例
func NewService(cfg aws.Config, appCfg *config.Config) *Service {
	return &Service{cfg: cfg, appCfg: appCfg}
}

// GetAccountID 獲取當前 AWS 帳戶 ID
func (s *Service) GetAccountID(ctx context.Context) (string, error) {
	stsClient := sts.NewFromConfig(s.cfg)
	result, err := stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", fmt.Errorf("failed to get caller identity: %w", err)
	}
	return *result.Account, nil
}

// GetEC2Info 獲取指定區域的 EC2 實例資訊
func (s *Service) GetEC2Info(ctx context.Context, region, org, lang string) ([]InstanceInfo, error) {
	fmt.Printf(i18n.GetMessage(lang, "creating_client")+"\n", region)

	// 使用指定區域創建 EC2 客戶端
	ec2Client := ec2.NewFromConfig(s.cfg, func(o *ec2.Options) {
		o.Region = region
	})

	// 獲取 EC2 實例信息
	response, err := ec2Client.DescribeInstances(ctx, &ec2.DescribeInstancesInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to describe instances in region %s: %w", region, err)
	}

	var instances []InstanceInfo
	settings := s.appCfg.Settings

	for _, reservation := range response.Reservations {
		for _, instance := range reservation.Instances {
			instanceID := aws.ToString(instance.InstanceId)
			instanceType := string(instance.InstanceType)

			// 獲取實例名稱
			name := fmt.Sprintf("Unnamed-%s", instanceID)
			for _, tag := range instance.Tags {
				if aws.ToString(tag.Key) == "Name" {
					name = aws.ToString(tag.Value)
					break
				}
			}

			// 獲取區域名稱（從配置）
			regionName := s.appCfg.GetRegionName(region)

			// 解析操作系統
			osType := "Linux"
			if instance.Platform != "" {
				osType = string(instance.Platform)
			}

			// 獲取配置信息
			configSpec, err := s.GetEC2InstanceSpec(ctx, region, instanceType)
			if err != nil {
				fmt.Printf(i18n.GetMessage(lang, "get_spec_failed")+"\n", instanceType, err)
				configSpec = "Unknown Spec"
			}

			// 獲取價格
			price, err := s.GetEC2Price(ctx, instanceType, region, osType, lang)
			if err != nil {
				fmt.Printf(i18n.GetMessage(lang, "get_price_failed")+"\n", instanceType, err)
				price = 0
			}

			info := InstanceInfo{
				OrderNumber:     "",                    // 留空
				Category:        settings.Category,    // 從配置讀取
				Supplier:        settings.Supplier,    // 從配置讀取
				ServerName:      name,                 // 從標籤獲取的 Name
				Platform:        "AWS",                // 固定值
				ServerType:      "云主机",               // 固定值
				ServerCode:      "",                   // 留空
				Department:      org,                  // 傳入的組織
				Usage:           "",                   // 留空
				Currency:        settings.Currency,    // 從配置讀取
				Discount:        settings.Discount,    // 從配置讀取
				HourlyRate:      price,                // 每小時費用
				Bandwidth:       "",                   // 留空
				PricePerMB:      "",                   // 留空
				BandwidthType:   "",                   // 留空
				OperatingSystem: osType,               // 操作系統
				Configuration:   configSpec,           // 配置信息
				RentStartDate:   "",                   // 留空
				RentEndDate:     "",                   // 留空
				Region:          regionName,           // 使用映射後的城市
				Remarks:         instanceType,         // 型號
			}

			instances = append(instances, info)
		}
	}

	return instances, nil
}

// GetEC2InstanceSpec 獲取 EC2 實例類型規格
func (s *Service) GetEC2InstanceSpec(ctx context.Context, region, instanceType string) (string, error) {
	ec2Client := ec2.NewFromConfig(s.cfg, func(o *ec2.Options) {
		o.Region = region
	})

	response, err := ec2Client.DescribeInstanceTypes(ctx, &ec2.DescribeInstanceTypesInput{
		InstanceTypes: []ec2types.InstanceType{ec2types.InstanceType(instanceType)},
	})
	if err != nil {
		return "", fmt.Errorf("failed to describe instance type %s: %w", instanceType, err)
	}

	if len(response.InstanceTypes) == 0 {
		return "Unknown Spec", nil
	}

	it := response.InstanceTypes[0]
	vcpus := aws.ToInt32(it.VCpuInfo.DefaultVCpus)
	memoryMB := aws.ToInt64(it.MemoryInfo.SizeInMiB)
	memoryGB := memoryMB / 1024

	return fmt.Sprintf("%dU %dGB", vcpus, memoryGB), nil
}

// GetEC2Price 獲取 EC2 實例每小時價格
func (s *Service) GetEC2Price(ctx context.Context, instanceType, region, operatingSystem, lang string) (float64, error) {
	// Pricing API 只在 us-east-1 可用
	pricingClient := pricing.NewFromConfig(s.cfg, func(o *pricing.Options) {
		o.Region = "us-east-1"
	})

	// 使用配置中的區域全名映射
	awsRegionName := s.appCfg.GetAWSRegionFullName(region)

	response, err := pricingClient.GetProducts(ctx, &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonEC2"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("instanceType"), Value: aws.String(instanceType)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("location"), Value: aws.String(awsRegionName)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("operatingSystem"), Value: aws.String(operatingSystem)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("preInstalledSw"), Value: aws.String("NA")},
			{Type: types.FilterTypeTermMatch, Field: aws.String("tenancy"), Value: aws.String("Shared")},
			{Type: types.FilterTypeTermMatch, Field: aws.String("capacitystatus"), Value: aws.String("Used")},
		},
		MaxResults: aws.Int32(1),
	})
	if err != nil {
		return 0, fmt.Errorf("failed to get pricing: %w", err)
	}

	if len(response.PriceList) == 0 {
		fmt.Printf(i18n.GetMessage(lang, "price_not_found")+"\n", instanceType, region, operatingSystem)
		return 0, nil
	}

	// 解析價格 JSON
	var priceItem map[string]interface{}
	if err := json.Unmarshal([]byte(response.PriceList[0]), &priceItem); err != nil {
		return 0, fmt.Errorf("failed to parse price JSON: %w", err)
	}

	// 提取價格
	price, err := extractPriceFromJSON(priceItem)
	if err != nil {
		return 0, err
	}

	return price, nil
}

// extractPriceFromJSON 從價格 JSON 中提取小時價格
func extractPriceFromJSON(priceItem map[string]interface{}) (float64, error) {
	terms, ok := priceItem["terms"].(map[string]interface{})
	if !ok {
		return 0, fmt.Errorf("terms not found in price item")
	}

	onDemand, ok := terms["OnDemand"].(map[string]interface{})
	if !ok {
		return 0, fmt.Errorf("OnDemand terms not found")
	}

	// 獲取第一個 onDemand 項目
	for _, v := range onDemand {
		onDemandItem, ok := v.(map[string]interface{})
		if !ok {
			continue
		}

		priceDimensions, ok := onDemandItem["priceDimensions"].(map[string]interface{})
		if !ok {
			continue
		}

		// 獲取第一個 priceDimension
		for _, pd := range priceDimensions {
			priceDim, ok := pd.(map[string]interface{})
			if !ok {
				continue
			}

			pricePerUnit, ok := priceDim["pricePerUnit"].(map[string]interface{})
			if !ok {
				continue
			}

			usdPrice, ok := pricePerUnit["USD"].(string)
			if !ok {
				continue
			}

			var price float64
			fmt.Sscanf(usdPrice, "%f", &price)
			return price, nil
		}
	}

	return 0, fmt.Errorf("could not extract price from JSON")
}
