package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"reporting-service/domain"
)

var (
	identifierRegex        = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
	schemaQualifiedRegex   = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(?:\.[a-zA-Z_][a-zA-Z0-9_]*)?$`)
	
	allowedAggFuncs = map[string]bool{
		"SUM":   true,
		"COUNT": true,
		"AVG":   true,
		"MIN":   true,
		"MAX":   true,
	}

	allowedJoinTypes = map[string]bool{
		"INNER": true,
		"LEFT":  true,
		"RIGHT": true,
		"FULL":  true,
		"JOIN":  true,
	}
)

// isValidIdentifier ensures a name contains only safe alphanumeric/underscore characters.
func isValidIdentifier(s string) bool {
	return identifierRegex.MatchString(s)
}

// isValidSchemaQualifiedIdentifier allows at most one dot in a schema-qualified table name.
func isValidSchemaQualifiedIdentifier(s string) bool {
	return schemaQualifiedRegex.MatchString(s)
}

// BuildQuery compiles the dynamic report template and dynamic user request into safe SQL strings and query parameters.
func BuildQuery(config *domain.ReportConfig, req domain.ReportDataRequest) (string, []interface{}, string, []interface{}, error) {
	if config == nil || config.Template == nil {
		return "", nil, "", nil, errors.New("report config or template is missing")
	}

	// 1. Sanitize base template inputs
	if !isValidSchemaQualifiedIdentifier(config.Template.BaseTable) {
		return "", nil, "", nil, fmt.Errorf("invalid base table identifier: %q", config.Template.BaseTable)
	}

	// Index columns by alias for quick access and validation
	colMap := make(map[string]domain.ReportColumn)
	for _, col := range config.Columns {
		if !isValidIdentifier(col.TableAlias) {
			return "", nil, "", nil, fmt.Errorf("invalid table alias identifier: %q", col.TableAlias)
		}
		if !isValidIdentifier(col.ColumnName) {
			return "", nil, "", nil, fmt.Errorf("invalid column name identifier: %q", col.ColumnName)
		}
		if !isValidIdentifier(col.Alias) {
			return "", nil, "", nil, fmt.Errorf("invalid column alias identifier: %q", col.Alias)
		}
		if col.AggregationFunc != nil {
			aggUpper := strings.ToUpper(*col.AggregationFunc)
			if !allowedAggFuncs[aggUpper] {
				return "", nil, "", nil, fmt.Errorf("unsupported aggregation function: %q", *col.AggregationFunc)
			}
		}
		colMap[col.Alias] = col
	}

	// 2. Identify Selected Columns
	var selectCols []domain.ReportColumn
	if len(req.SelectedColumns) == 0 {
		// Default: Select all configured selectable columns
		for _, col := range config.Columns {
			if col.IsSelectable {
				selectCols = append(selectCols, col)
			}
		}
	} else {
		// Select requested columns
		for _, alias := range req.SelectedColumns {
			col, exists := colMap[alias]
			if !exists {
				return "", nil, "", nil, fmt.Errorf("column %q does not exist in template", alias)
			}
			if !col.IsSelectable {
				return "", nil, "", nil, fmt.Errorf("column %q is not marked as selectable", alias)
			}
			selectCols = append(selectCols, col)
		}
	}

	if len(selectCols) == 0 {
		return "", nil, "", nil, errors.New("no columns selected for query execution")
	}

	// 3. Build SELECT Clause & check for aggregations
	var selectClauses []string
	var groupByClauses []string
	hasAggregation := false

	for _, col := range selectCols {
		expr := fmt.Sprintf("%s.%s", col.TableAlias, col.ColumnName)
		if col.AggregationFunc != nil && *col.AggregationFunc != "" {
			hasAggregation = true
			selectClauses = append(selectClauses, fmt.Sprintf("%s(%s) AS %s", strings.ToUpper(*col.AggregationFunc), expr, col.Alias))
		} else {
			selectClauses = append(selectClauses, fmt.Sprintf("%s AS %s", expr, col.Alias))
			groupByClauses = append(groupByClauses, expr)
		}
	}

	// 4. Build FROM and JOIN Clauses
	var joinClauses []string
	for _, join := range config.Joins {
		joinType := strings.ToUpper(join.JoinType)
		if !allowedJoinTypes[joinType] {
			return "", nil, "", nil, fmt.Errorf("unsupported join type: %q", join.JoinType)
		}
		if !isValidSchemaQualifiedIdentifier(join.TableName) || !isValidIdentifier(join.Alias) ||
			!isValidIdentifier(join.OnLeftTable) || !isValidIdentifier(join.OnLeftColumn) ||
			!isValidIdentifier(join.OnRightTable) || !isValidIdentifier(join.OnRightColumn) {
			return "", nil, "", nil, fmt.Errorf("invalid identifiers in join configuration: %s", join.Alias)
		}
		joinClauses = append(joinClauses, fmt.Sprintf("%s JOIN %s AS %s ON %s.%s = %s.%s",
			joinType, join.TableName, join.Alias,
			join.OnLeftTable, join.OnLeftColumn,
			join.OnRightTable, join.OnRightColumn))
	}

	// 5. Build WHERE (Filters) with Parameterization
	var whereClauses []string
	var args []interface{}
	paramIndex := 1

	for _, filter := range req.Filters {
		col, exists := colMap[filter.ColumnAlias]
		if !exists {
			return "", nil, "", nil, fmt.Errorf("filter column alias %q does not exist", filter.ColumnAlias)
		}
		if !col.IsFilterable {
			return "", nil, "", nil, fmt.Errorf("column %q is not marked as filterable", filter.ColumnAlias)
		}

		expr := fmt.Sprintf("%s.%s", col.TableAlias, col.ColumnName)
		op := filter.Operator

		switch op {
		case domain.OpEquals:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'equals' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s = $%d", expr, paramIndex))
			args = append(args, filter.Values[0])
			paramIndex++

		case domain.OpNotEquals:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'not_equals' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s != $%d", expr, paramIndex))
			args = append(args, filter.Values[0])
			paramIndex++

		case domain.OpContains:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'contains' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s ILIKE $%d", expr, paramIndex))
			args = append(args, "%"+filter.Values[0]+"%")
			paramIndex++

		case domain.OpGt:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'gt' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s > $%d", expr, paramIndex))
			args = append(args, filter.Values[0])
			paramIndex++

		case domain.OpLt:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'lt' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s < $%d", expr, paramIndex))
			args = append(args, filter.Values[0])
			paramIndex++

		case domain.OpGte:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'gte' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s >= $%d", expr, paramIndex))
			args = append(args, filter.Values[0])
			paramIndex++

		case domain.OpLte:
			if len(filter.Values) != 1 {
				return "", nil, "", nil, fmt.Errorf("operator 'lte' requires exactly 1 value for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s <= $%d", expr, paramIndex))
			args = append(args, filter.Values[0])
			paramIndex++

		case domain.OpBetween:
			if len(filter.Values) != 2 {
				return "", nil, "", nil, fmt.Errorf("operator 'between' requires exactly 2 values for column %q", col.Alias)
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s BETWEEN $%d AND $%d", expr, paramIndex, paramIndex+1))
			args = append(args, filter.Values[0], filter.Values[1])
			paramIndex += 2

		case domain.OpIn:
			if len(filter.Values) == 0 {
				return "", nil, "", nil, fmt.Errorf("operator 'in' requires at least 1 value for column %q", col.Alias)
			}
			var placeHolders []string
			for _, v := range filter.Values {
				placeHolders = append(placeHolders, fmt.Sprintf("$%d", paramIndex))
				args = append(args, v)
				paramIndex++
			}
			whereClauses = append(whereClauses, fmt.Sprintf("%s IN (%s)", expr, strings.Join(placeHolders, ", ")))

		default:
			return "", nil, "", nil, fmt.Errorf("unsupported filter operator: %q", op)
		}
	}

	// 6. Build SQL Query structures (separating Core vs Pagination components)
	baseSelect := strings.Join(selectClauses, ", ")
	baseFrom := config.Template.BaseTable
	baseJoin := strings.Join(joinClauses, " ")
	
	baseWhere := ""
	if len(whereClauses) > 0 {
		baseWhere = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	baseGroupBy := ""
	if hasAggregation && len(groupByClauses) > 0 {
		baseGroupBy = "GROUP BY " + strings.Join(groupByClauses, ", ")
	}

	// 7. Assemble core query (no sorting/pagination)
	coreParts := []string{
		"SELECT", baseSelect,
		"FROM", baseFrom,
	}
	if baseJoin != "" {
		coreParts = append(coreParts, baseJoin)
	}
	if baseWhere != "" {
		coreParts = append(coreParts, baseWhere)
	}
	if baseGroupBy != "" {
		coreParts = append(coreParts, baseGroupBy)
	}
	coreQuery := strings.Join(coreParts, " ")

	// 8. Build COUNT query wrapper (safe for aggregates)
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM (%s) AS count_temp", coreQuery)
	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)

	// 9. Build ORDER BY
	var orderClauses []string
	for _, s := range req.Sort {
		col, exists := colMap[s.ColumnAlias]
		if !exists {
			return "", nil, "", nil, fmt.Errorf("sort column alias %q does not exist", s.ColumnAlias)
		}
		if !col.IsSortable {
			return "", nil, "", nil, fmt.Errorf("column %q is not marked as sortable", s.ColumnAlias)
		}

		dir := strings.ToUpper(s.Direction)
		if dir != "ASC" && dir != "DESC" {
			dir = "ASC" // default
		}
		if col.AggregationFunc != nil && *col.AggregationFunc != "" {
			orderClauses = append(orderClauses, fmt.Sprintf("%s(%s.%s) %s", strings.ToUpper(*col.AggregationFunc), col.TableAlias, col.ColumnName, dir))
		} else {
			orderClauses = append(orderClauses, fmt.Sprintf("%s.%s %s", col.TableAlias, col.ColumnName, dir))
		}
	}

	dataParts := []string{coreQuery}
	if len(orderClauses) > 0 {
		dataParts = append(dataParts, "ORDER BY "+strings.Join(orderClauses, ", "))
	}

	// 10. Build PAGINATION (Limit/Offset)
	if req.Pagination.Limit > 0 {
		dataParts = append(dataParts, fmt.Sprintf("LIMIT $%d", paramIndex))
		args = append(args, req.Pagination.Limit)
		paramIndex++
	}
	if req.Pagination.Offset > 0 {
		dataParts = append(dataParts, fmt.Sprintf("OFFSET $%d", paramIndex))
		args = append(args, req.Pagination.Offset)
		paramIndex++
	}
	dataQuery := strings.Join(dataParts, " ")

	return dataQuery, args, countQuery, countArgs, nil
}
