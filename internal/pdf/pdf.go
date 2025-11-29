package pdf

import (
	"bytes"
	"fmt"
	"time"
	"link-checker/internal/models"

	"github.com/jung-kurt/gofpdf"
)

func GenerateReport(lists []*models.LinkList) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.AddUTF8Font("dejavu", "", "assets/fonts/DejaVuSans.ttf")
	pdf.AddUTF8Font("dejavuBold", "", "assets/fonts/DejaVuSans-Bold.ttf")

	pdf.SetFont("dejavuBold", "", 16)
	pdf.Cell(40, 12, "Отчет о статусе интернет-ресурсов")
	pdf.Ln(12)

	pdf.SetFont("dejavu", "", 12)
	pdf.Cell(40, 8, fmt.Sprintf("Сгенерировано: %s", time.Now().Format("02.01.2006 15:04:05")))
	pdf.Ln(8)
	pdf.SetFont("dejavuBold", "", 13)
	pdf.Cell(40, 8, fmt.Sprintf("Total tasks: %d", len(lists)))
	pdf.Ln(12)

	for _, list := range lists {
		pdf.SetFont("dejavuBold", "", 12)
		pdf.Cell(40, 8, fmt.Sprintf("Задача #%d", list.Id))
		pdf.Ln(6)
		pdf.Cell(40, 6, fmt.Sprintf("Количество ссылок: %d", len(list.Results)))
		pdf.Ln(6)

		available := 0
		unavailable := 0
		for _, result := range list.Results {
			if result.Status == "available" {
				available++
			} else {
				unavailable++
			}
		}
		
		pdf.Cell(40, 6, fmt.Sprintf("Доступно: %d, Недоступно: %d", available, unavailable))
		pdf.Ln(8)

		if len(list.Results) > 0 {
			pdf.SetFont("dejavuBold", "", 10)
			pdf.CellFormat(120, 8, "URL", "1", 0, "L", false, 0, "")
			pdf.CellFormat(30, 8, "Статус", "1", 0, "C", false, 0, "")
			pdf.Ln(8)
			pdf.SetFont("dejavu", "", 10)
			for _, result := range list.Results {
				pdf.CellFormat(120, 6, truncateString(result.Url, 60), "1", 0, "L", false, 0, "")
				
				if result.Status == "available" {
					pdf.SetTextColor(0, 128, 0) 
				} else {
					pdf.SetTextColor(255, 0, 0)
				}
				pdf.CellFormat(30, 6, result.Status, "1", 0, "C", false, 0, "")
				pdf.SetTextColor(0, 0, 0)
				pdf.Ln(6)
			}
		} else {
			pdf.Cell(40, 6, "Результаты проверки еще не готовы")
			pdf.Ln(6)
		}

		pdf.Ln(10)
	}
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	
	return buf.Bytes(), nil
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}