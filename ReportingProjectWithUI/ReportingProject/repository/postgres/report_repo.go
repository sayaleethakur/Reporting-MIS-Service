package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"reporting-service/domain"
)

type PostgresReportRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresReportRepository creates a new Postgres implementation of ReportRepository.
func NewPostgresReportRepository(pool *pgxpool.Pool) domain.ReportRepository {
	return &PostgresReportRepository{pool: pool}
}

// ListTemplates fetches all available report templates.
func (r *PostgresReportRepository) ListTemplates(ctx context.Context) ([]domain.ReportTemplate, error) {
	query := `SELECT id, code, name, description, base_table, created_at, updated_at 
	          FROM report.report_templates 
	          ORDER BY name ASC`
	
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	var templates []domain.ReportTemplate
	for rows.Next() {
		var t domain.ReportTemplate
		err := rows.Scan(&t.ID, &t.Code, &t.Name, &t.Description, &t.BaseTable, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template row: %w", err)
		}
		templates = append(templates, t)
	}

	return templates, nil
}

// GetTemplateByCode fetches a template by its unique code.
func (r *PostgresReportRepository) GetTemplateByCode(ctx context.Context, code string) (*domain.ReportTemplate, error) {
	query := `SELECT id, code, name, description, base_table, created_at, updated_at 
	          FROM report.report_templates 
	          WHERE code = $1`
	
	var t domain.ReportTemplate
	err := r.pool.QueryRow(ctx, query, code).Scan(
		&t.ID, &t.Code, &t.Name, &t.Description, &t.BaseTable, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("report template not found: %s", code)
		}
		return nil, fmt.Errorf("failed to fetch template by code: %w", err)
	}

	return &t, nil
}

// GetJoinsByTemplateID fetches join metadata ordered by join_order.
func (r *PostgresReportRepository) GetJoinsByTemplateID(ctx context.Context, templateID string) ([]domain.ReportJoin, error) {
	query := `SELECT id, template_id, join_type, table_name, alias, on_left_table, on_left_column, on_right_table, on_right_column, join_order 
	          FROM report.report_joins 
	          WHERE template_id = $1 
	          ORDER BY join_order ASC`
	
	rows, err := r.pool.Query(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch report joins: %w", err)
	}
	defer rows.Close()

	var joins []domain.ReportJoin
	for rows.Next() {
		var j domain.ReportJoin
		err := rows.Scan(
			&j.ID, &j.TemplateID, &j.JoinType, &j.TableName, &j.Alias,
			&j.OnLeftTable, &j.OnLeftColumn, &j.OnRightTable, &j.OnRightColumn, &j.JoinOrder,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan join row: %w", err)
		}
		joins = append(joins, j)
	}

	return joins, nil
}

// GetColumnsByTemplateID fetches column schema mappings.
func (r *PostgresReportRepository) GetColumnsByTemplateID(ctx context.Context, templateID string) ([]domain.ReportColumn, error) {
	query := `SELECT id, template_id, table_alias, column_name, alias, display_name, data_type, aggregation_func, is_selectable, is_filterable, is_sortable, is_groupable 
	          FROM report.report_columns 
	          WHERE template_id = $1`
	
	rows, err := r.pool.Query(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch report columns: %w", err)
	}
	defer rows.Close()

	var cols []domain.ReportColumn
	for rows.Next() {
		var c domain.ReportColumn
		err := rows.Scan(
			&c.ID, &c.TemplateID, &c.TableAlias, &c.ColumnName, &c.Alias, &c.DisplayName,
			&c.DataType, &c.AggregationFunc, &c.IsSelectable, &c.IsFilterable, &c.IsSortable, &c.IsGroupable,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan column row: %w", err)
		}
		cols = append(cols, c)
	}

	return cols, nil
}

// ExecuteQuery runs the compiled SQL statement and parses arbitrary rows into standard Go maps.
func (r *PostgresReportRepository) ExecuteQuery(ctx context.Context, query string, args []interface{}) ([]map[string]interface{}, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to execute dynamic query: %w", err)
	}
	defer rows.Close()

	fields := rows.FieldDescriptions()
	columns := make([]string, len(fields))
	for i, f := range fields {
		columns[i] = string(f.Name)
	}

	results := []map[string]interface{}{}
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("failed to extract row values: %w", err)
		}

		rowMap := make(map[string]interface{})
		for i, colName := range columns {
			val := values[i]
			// Convert pgtype.Numeric (decimals) to standard float64 for clean JSON serialization
			if num, ok := val.(pgtype.Numeric); ok {
				if num.Valid {
					if fVal, err := num.Float64Value(); err == nil {
						rowMap[colName] = fVal.Float64
					} else {
						rowMap[colName] = nil
					}
				} else {
					rowMap[colName] = nil
				}
			} else {
				rowMap[colName] = val
			}
		}
		results = append(results, rowMap)
	}

	return results, nil
}

// ExecuteCountQuery executes a SELECT COUNT wrapper query.
func (r *PostgresReportRepository) ExecuteCountQuery(ctx context.Context, query string, args []interface{}) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to execute count query: %w", err)
	}
	return count, nil
}
