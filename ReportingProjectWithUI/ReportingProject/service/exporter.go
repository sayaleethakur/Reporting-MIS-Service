package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"time"

	"reporting-service/domain"

	"github.com/xuri/excelize/v2"
)

// ExcelStreamWriter manages chunked writing to Excel sheets using excelize.StreamWriter
type ExcelStreamWriter struct {
	file       *excelize.File
	columns    []domain.ReportColumn
	maxRows    int // e.g. 10000
	rowCount   int // rows written in current sheet
	sheetCount int // total sheets created
	sw         *excelize.StreamWriter
	hStyle     int
	dStyle     int
}

// NewExcelStreamWriter initializes a stream writer with custom corporate formatting and fonts.
func NewExcelStreamWriter(columns []domain.ReportColumn, maxRows int) (*ExcelStreamWriter, error) {
	f := excelize.NewFile()

	hStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Family: "Segoe UI", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"1F4E79"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "top", Color: "A6A6A6", Style: 1},
			{Type: "bottom", Color: "A6A6A6", Style: 2},
			{Type: "left", Color: "A6A6A6", Style: 1},
			{Type: "right", Color: "A6A6A6", Style: 1},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create header style: %w", err)
	}

	dStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Family: "Segoe UI", Size: 10},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border: []excelize.Border{
			{Type: "top", Color: "E0E0E0", Style: 1},
			{Type: "bottom", Color: "E0E0E0", Style: 1},
			{Type: "left", Color: "E0E0E0", Style: 1},
			{Type: "right", Color: "E0E0E0", Style: 1},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create data style: %w", err)
	}

	esw := &ExcelStreamWriter{
		file:    f,
		columns: columns,
		maxRows: maxRows,
		hStyle:  hStyle,
		dStyle:  dStyle,
	}

	if err := esw.startNewSheet(); err != nil {
		return nil, err
	}

	return esw, nil
}

func (e *ExcelStreamWriter) startNewSheet() error {
	e.sheetCount++
	sheetName := fmt.Sprintf("Report_Page_%d", e.sheetCount)

	if e.sheetCount == 1 {
		if err := e.file.SetSheetName("Sheet1", sheetName); err != nil {
			return err
		}
	} else {
		if _, err := e.file.NewSheet(sheetName); err != nil {
			return err
		}
	}

	sw, err := e.file.NewStreamWriter(sheetName)
	if err != nil {
		return err
	}
	e.sw = sw
	e.rowCount = 0

	// Set column widths BEFORE writing rows (OOM safe method)
	for i, col := range e.columns {
		width := float64(len(col.DisplayName) + 6)
		if width < 18 {
			width = 18
		}
		// sw.SetColWidth takes column index starting at 1
		_ = e.sw.SetColWidth(i+1, i+1, width)
	}

	headerRow := make([]interface{}, len(e.columns))
	for i, col := range e.columns {
		headerRow[i] = excelize.Cell{
			StyleID: e.hStyle,
			Value:   col.DisplayName,
		}
	}

	if err := e.sw.SetRow("A1", headerRow, excelize.RowOpts{Height: 26}); err != nil {
		return err
	}
	e.rowCount++

	return nil
}

// WriteRow sets cell values.
func (e *ExcelStreamWriter) WriteRow(row map[string]interface{}) error {
	if e.rowCount >= e.maxRows {
		if err := e.sw.Flush(); err != nil {
			return err
		}
		if err := e.startNewSheet(); err != nil {
			return err
		}
	}

	rowNum := e.rowCount + 1
	cellName, err := excelize.CoordinatesToCellName(1, rowNum)
	if err != nil {
		return err
	}

	dataRow := make([]interface{}, len(e.columns))
	for i, col := range e.columns {
		val := row[col.Alias]
		dataRow[i] = excelize.Cell{
			StyleID: e.dStyle,
			Value:   val,
		}
	}

	if err := e.sw.SetRow(cellName, dataRow, excelize.RowOpts{Height: 20}); err != nil {
		return err
	}
	e.rowCount++

	return nil
}

// Close flushes active sheets and returns buffer bytes.
func (e *ExcelStreamWriter) Close() ([]byte, error) {
	if err := e.sw.Flush(); err != nil {
		return nil, err
	}

	buf, err := e.file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to save Excel workbook: %w", err)
	}

	return buf.Bytes(), nil
}

// CSVStreamWriter handles dynamic writing to CSV byte buffers.
type CSVStreamWriter struct {
	writer  *csv.Writer
	buffer  *bytes.Buffer
	columns []domain.ReportColumn
}

// NewCSVStreamWriter builds a new CSV writer initialized with headers.
func NewCSVStreamWriter(columns []domain.ReportColumn) *CSVStreamWriter {
	buf := new(bytes.Buffer)
	writer := csv.NewWriter(buf)

	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = col.DisplayName
	}
	_ = writer.Write(headers)

	return &CSVStreamWriter{
		writer:  writer,
		buffer:  buf,
		columns: columns,
	}
}

// WriteRow appends a single row mapping record to the CSV buffer.
func (c *CSVStreamWriter) WriteRow(row map[string]interface{}) error {
	record := make([]string, len(c.columns))
	for i, col := range c.columns {
		record[i] = formatValue(row[col.Alias])
	}
	return c.writer.Write(record)
}

// Bytes flushes pending records and returns bytes.
func (c *CSVStreamWriter) Bytes() []byte {
	c.writer.Flush()
	return c.buffer.Bytes()
}

// formatValue maps a dynamic type into its string representation.
func formatValue(val interface{}) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case time.Time:
		return v.Format("2006-01-02 15:04:05")
	case *time.Time:
		if v == nil {
			return ""
		}
		return v.Format("2006-01-02 15:04:05")
	default:
		return fmt.Sprintf("%v", val)
	}
}
