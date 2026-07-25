package service

import (
	"context"
	"fmt"
	"strings"

	"reporting-service/domain"
)

type ReportServiceImpl struct {
	repo domain.ReportRepository
}

// NewReportService builds a new instance of ReportService.
func NewReportService(repo domain.ReportRepository) domain.ReportService {
	return &ReportServiceImpl{repo: repo}
}

// ListTemplates retrieves all available template definitions.
func (s *ReportServiceImpl) ListTemplates(ctx context.Context) ([]domain.ReportTemplate, error) {
	return s.repo.ListTemplates(ctx)
}

// GetReportData coordinates configuration fetching, query building, execution, and meta formatting.
func (s *ReportServiceImpl) GetReportData(ctx context.Context, code string, req domain.ReportDataRequest) (*domain.ReportResponse, error) {
	// 1. Fetch template config
	config, err := s.loadReportConfig(ctx, code)
	if err != nil {
		return nil, err
	}

	// 2. Build parameterized queries
	dataSQL, dataArgs, countSQL, countArgs, err := BuildQuery(config, req)
	if err != nil {
		return nil, fmt.Errorf("query compilation failed: %w", err)
	}

	// 3. Execute total count query
	totalRecords, err := s.repo.ExecuteCountQuery(ctx, countSQL, countArgs)
	if err != nil {
		return nil, fmt.Errorf("failed to count records: %w", err)
	}

	// 4. Execute data query
	data, err := s.repo.ExecuteQuery(ctx, dataSQL, dataArgs)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	// 5. Build Column metadata for response projection
	colMap := make(map[string]domain.ReportColumn)
	for _, col := range config.Columns {
		colMap[col.Alias] = col
	}

	var activeColAliases []string
	if len(req.SelectedColumns) == 0 {
		for _, col := range config.Columns {
			if col.IsSelectable {
				activeColAliases = append(activeColAliases, col.Alias)
			}
		}
	} else {
		activeColAliases = req.SelectedColumns
	}

	var colsMetadata []domain.ColumnMetadata
	for _, alias := range activeColAliases {
		if col, ok := colMap[alias]; ok {
			colsMetadata = append(colsMetadata, domain.ColumnMetadata{
				Alias:        col.Alias,
				DisplayName:  col.DisplayName,
				DataType:     col.DataType,
				IsFilterable: col.IsFilterable,
			})
		}
	}

	return &domain.ReportResponse{
		Metadata: domain.ReportResponseMetadata{
			TotalRecords: totalRecords,
			Limit:        req.Pagination.Limit,
			Offset:       req.Pagination.Offset,
			Columns:      colsMetadata,
		},
		Data: data,
	}, nil
}

// ExportReport builds and exports a report as CSV or XLSX using batch streaming.
func (s *ReportServiceImpl) ExportReport(ctx context.Context, code string, req domain.ReportDataRequest, format string) ([]byte, string, error) {
	// 1. Fetch template config
	config, err := s.loadReportConfig(ctx, code)
	if err != nil {
		return nil, "", err
	}

	// 2. Gather Active Export Column Specs
	colMap := make(map[string]domain.ReportColumn)
	for _, col := range config.Columns {
		colMap[col.Alias] = col
	}

	var activeColAliases []string
	if len(req.SelectedColumns) == 0 {
		for _, col := range config.Columns {
			if col.IsSelectable {
				activeColAliases = append(activeColAliases, col.Alias)
			}
		}
	} else {
		activeColAliases = req.SelectedColumns
	}

	var activeCols []domain.ReportColumn
	for _, alias := range activeColAliases {
		if col, ok := colMap[alias]; ok {
			activeCols = append(activeCols, col)
		}
	}

	format = strings.ToLower(strings.TrimSpace(format))

	// 3. Initialize target stream writer based on request parameters
	var excelWriter *ExcelStreamWriter
	var csvWriter *CSVStreamWriter

	if format == "xlsx" || format == "excel" {
		// Stream to sheets, splitting at 10,000 rows per sheet
		excelWriter, err = NewExcelStreamWriter(activeCols, 10000)
		if err != nil {
			return nil, "", fmt.Errorf("failed to initialize excel stream writer: %w", err)
		}
	} else if format == "csv" {
		csvWriter = NewCSVStreamWriter(activeCols)
	} else {
		return nil, "", fmt.Errorf("unsupported export format: %q", format)
	}

	// 4. Batch query loop configuration (Fetch 5,000 rows per db query page)
	exportReq := req
	batchSize := 5000
	offset := 0

	for {
		exportReq.Pagination.Limit = batchSize
		exportReq.Pagination.Offset = offset

		// Compile SQL query for the current page offset
		dataSQL, dataArgs, _, _, err := BuildQuery(config, exportReq)
		if err != nil {
			return nil, "", fmt.Errorf("batch query compilation failed at offset %d: %w", offset, err)
		}

		// Execute batch query
		data, err := s.repo.ExecuteQuery(ctx, dataSQL, dataArgs)
		if err != nil {
			return nil, "", fmt.Errorf("failed to fetch batch at offset %d: %w", offset, err)
		}

		// Exit loop if no data was returned
		if len(data) == 0 {
			break
		}

		// Stream rows into the output builder
		for _, row := range data {
			if excelWriter != nil {
				if err := excelWriter.WriteRow(row); err != nil {
					return nil, "", fmt.Errorf("failed to write stream row: %w", err)
				}
			} else if csvWriter != nil {
				if err := csvWriter.WriteRow(row); err != nil {
					return nil, "", fmt.Errorf("failed to write csv stream row: %w", err)
				}
			}
		}

		// If returned batch is smaller than limit, we reached the end
		if len(data) < batchSize {
			break
		}

		// Advance database query cursor
		offset += batchSize
	}

	// 5. Package output bytes & return
	if excelWriter != nil {
		bytes, err := excelWriter.Close()
		if err != nil {
			return nil, "", err
		}
		return bytes, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	}

	return csvWriter.Bytes(), "text/csv", nil
}

// loadReportConfig fetches and packages a complete ReportConfig object.
func (s *ReportServiceImpl) loadReportConfig(ctx context.Context, code string) (*domain.ReportConfig, error) {
	template, err := s.repo.GetTemplateByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	joins, err := s.repo.GetJoinsByTemplateID(ctx, template.ID)
	if err != nil {
		return nil, err
	}

	columns, err := s.repo.GetColumnsByTemplateID(ctx, template.ID)
	if err != nil {
		return nil, err
	}

	return &domain.ReportConfig{
		Template: template,
		Joins:    joins,
		Columns:  columns,
	}, nil
}
