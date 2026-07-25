package domain

import (
	"context"
	"time"
)

// ReportTemplate represents a report configuration template.
type ReportTemplate struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	BaseTable   string    `json:"base_table"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ReportJoin represents a SQL JOIN definition associated with a report template.
type ReportJoin struct {
	ID             string `json:"id"`
	TemplateID     string `json:"template_id"`
	JoinType       string `json:"join_type"` // e.g. INNER, LEFT, RIGHT
	TableName      string `json:"table_name"`
	Alias          string `json:"alias"`
	OnLeftTable    string `json:"on_left_table"`
	OnLeftColumn   string `json:"on_left_column"`
	OnRightTable   string `json:"on_right_table"`
	OnRightColumn  string `json:"on_right_column"`
	JoinOrder      int    `json:"join_order"`
}

// ReportColumn represents a selectable, filterable, or sortable column mapping.
type ReportColumn struct {
	ID              string  `json:"id"`
	TemplateID      string  `json:"template_id"`
	TableAlias      string  `json:"table_alias"`
	ColumnName      string  `json:"column_name"`
	Alias           string  `json:"alias"`
	DisplayName     string  `json:"display_name"`
	DataType        string  `json:"data_type"` // string, number, boolean, date, datetime
	AggregationFunc *string `json:"aggregation_func"` // e.g. SUM, COUNT, AVG, MIN, MAX (nullable)
	IsSelectable    bool    `json:"is_selectable"`
	IsFilterable    bool    `json:"is_filterable"`
	IsSortable      bool    `json:"is_sortable"`
	IsGroupable     bool    `json:"is_groupable"`
}

// ReportConfig aggregates a template and all its associated joins and columns.
type ReportConfig struct {
	Template *ReportTemplate
	Joins    []ReportJoin
	Columns  []ReportColumn
}

// FilterOperator defines allowed filtering operations.
type FilterOperator string

const (
	OpEquals     FilterOperator = "equals"
	OpNotEquals  FilterOperator = "not_equals"
	OpContains   FilterOperator = "contains"
	OpGt         FilterOperator = "gt"
	OpLt         FilterOperator = "lt"
	OpGte        FilterOperator = "gte"
	OpLte        FilterOperator = "lte"
	OpBetween    FilterOperator = "between"
	OpIn         FilterOperator = "in"
)

// FilterRequest represents a client-supplied query filter.
type FilterRequest struct {
	ColumnAlias string         `json:"column_alias"`
	Operator    FilterOperator `json:"operator"`
	Values      []string       `json:"values"`
}

// SortRequest represents sorting directions.
type SortRequest struct {
	ColumnAlias string `json:"column_alias"`
	Direction   string `json:"direction"` // ASC or DESC
}

// PaginationRequest represents paging limits.
type PaginationRequest struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// ReportDataRequest represents the body of a client query payload.
type ReportDataRequest struct {
	SelectedColumns []string          `json:"selected_columns"`
	Filters         []FilterRequest   `json:"filters"`
	Sort            []SortRequest     `json:"sort"`
	Pagination      PaginationRequest `json:"pagination"`
}

// ColumnMetadata is returned in response payloads to help clients render tables dynamically.
type ColumnMetadata struct {
	Alias        string `json:"alias"`
	DisplayName  string `json:"display_name"`
	DataType     string `json:"data_type"`
	IsFilterable bool   `json:"is_filterable"`
}

// ReportResponseMetadata encloses information about the output dataset.
type ReportResponseMetadata struct {
	TotalRecords int64            `json:"total_records"`
	Limit        int              `json:"limit"`
	Offset       int              `json:"offset"`
	Columns      []ColumnMetadata `json:"columns"`
}

// ReportResponse is the standardized payload returned to clients.
type ReportResponse struct {
	Metadata ReportResponseMetadata   `json:"metadata"`
	Data     []map[string]interface{} `json:"data"`
}

// ReportRepository defines abstractions for database schema queries.
type ReportRepository interface {
	ListTemplates(ctx context.Context) ([]ReportTemplate, error)
	GetTemplateByCode(ctx context.Context, code string) (*ReportTemplate, error)
	GetJoinsByTemplateID(ctx context.Context, templateID string) ([]ReportJoin, error)
	GetColumnsByTemplateID(ctx context.Context, templateID string) ([]ReportColumn, error)
	ExecuteQuery(ctx context.Context, query string, args []interface{}) ([]map[string]interface{}, error)
	ExecuteCountQuery(ctx context.Context, query string, args []interface{}) (int64, error)
}

// ReportService coordinates the reporting flow.
type ReportService interface {
	ListTemplates(ctx context.Context) ([]ReportTemplate, error)
	GetReportData(ctx context.Context, code string, req ReportDataRequest) (*ReportResponse, error)
	ExportReport(ctx context.Context, code string, req ReportDataRequest, format string) ([]byte, string, error)
}
