package ec2service

import (
	"fmt"

	"github.com/xuri/excelize/v2"

	"ec2-list/internal/i18n"
)

// ExportToExcel 將實例信息導出到 Excel 文件
func ExportToExcel(instances []InstanceInfo, filename string, lang string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"

	// 根據語言獲取表頭
	headers := i18n.GetHeaders(lang)

	// 設置表頭樣式（背景色 #DDEBF7）
	headerStyle, err := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"DDEBF7"},
			Pattern: 1,
		},
		Font: &excelize.Font{
			Bold: true,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create header style: %w", err)
	}

	// 寫入表頭
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
		f.SetCellStyle(sheetName, cell, cell, headerStyle)
	}

	// 寫入資料行
	for rowIdx, inst := range instances {
		row := rowIdx + 2 // 從第二行開始（第一行是表頭）

		values := []interface{}{
			inst.OrderNumber,
			inst.Category,
			inst.Supplier,
			inst.ServerName,
			inst.Platform,
			inst.ServerType,
			inst.ServerCode,
			inst.Department,
			inst.Usage,
			inst.Currency,
			inst.Discount,
			inst.HourlyRate,
			inst.Bandwidth,
			inst.PricePerMB,
			inst.BandwidthType,
			inst.OperatingSystem,
			inst.Configuration,
			inst.RentStartDate,
			inst.RentEndDate,
			inst.Region,
			inst.Remarks,
		}

		for colIdx, value := range values {
			cell, _ := excelize.CoordinatesToCellName(colIdx+1, row)
			f.SetCellValue(sheetName, cell, value)
		}
	}

	// 自動調整列寬
	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheetName, col, col, 15)
	}

	// 保存文件
	if err := f.SaveAs(filename); err != nil {
		return fmt.Errorf("failed to save Excel file: %w", err)
	}

	return nil
}
