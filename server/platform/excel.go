package platform

import (
	"fmt"
	"net/http"

	"github.com/xuri/excelize/v2"
)

// ExcelSheet describes a single worksheet inside a styled .xlsx workbook.
type ExcelSheet struct {
	Name    string
	Headers []string
	Rows    [][]any
}

// WriteExcel streams a multi-sheet styled .xlsx workbook with frozen header rows and auto-widths.
func WriteExcel(w http.ResponseWriter, filename string, sheets []ExcelSheet) error {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"0F766E"}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Horizontal: "left"},
		Border: []excelize.Border{
			{Type: "bottom", Color: "0D5C56", Style: 2},
		},
	})
	zebraStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"F8FAFC"}, Pattern: 1},
	})

	for idx, s := range sheets {
		sheetName := s.Name
		if sheetName == "" {
			sheetName = fmt.Sprintf("Sheet%d", idx+1)
		}
		if len(sheetName) > 31 {
			sheetName = sheetName[:31]
		}
		if idx == 0 {
			_ = f.SetSheetName("Sheet1", sheetName)
		} else {
			_, _ = f.NewSheet(sheetName)
		}

		// Write headers
		for ci, h := range s.Headers {
			cell, _ := excelize.CoordinatesToCellName(ci+1, 1)
			_ = f.SetCellValue(sheetName, cell, h)
			_ = f.SetCellStyle(sheetName, cell, cell, headerStyle)
		}
		_ = f.SetRowHeight(sheetName, 1, 24)
		_ = f.SetPanes(sheetName, &excelize.Panes{
			Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft",
		})

		// Write rows
		for ri, row := range s.Rows {
			for ci, val := range row {
				cell, _ := excelize.CoordinatesToCellName(ci+1, ri+2)
				switch v := val.(type) {
				case string:
					_ = f.SetCellValue(sheetName, cell, CSVSafe(v))
				default:
					_ = f.SetCellValue(sheetName, cell, val)
				}
				if ri%2 == 1 {
					_ = f.SetCellStyle(sheetName, cell, cell, zebraStyle)
				}
			}
		}

		// Best-effort column widths
		for ci, h := range s.Headers {
			col, _ := excelize.ColumnNumberToName(ci + 1)
			maxLen := len(h)
			for _, row := range s.Rows {
				if ci < len(row) {
					if l := len(fmt.Sprint(row[ci])); l > maxLen {
						maxLen = l
					}
				}
			}
			if maxLen > 38 {
				maxLen = 38
			}
			_ = f.SetColWidth(sheetName, col, col, float64(maxLen+4))
		}
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return f.Write(w)
}

// ParseExcelUpload reads the first worksheet of an uploaded .xlsx file (multipart field 'file').
func ParseExcelUpload(r *http.Request) ([][]string, error) {
	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	xf, err := excelize.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = xf.Close() }()
	sheetList := xf.GetSheetList()
	if len(sheetList) == 0 {
		return nil, fmt.Errorf("workbook has no sheets")
	}
	return xf.GetRows(sheetList[0])
}
