package service

import (
	"strings"
	"testing"

	"reporting-service/domain"
)

func getMockConfig() *domain.ReportConfig {
	aggSum := "SUM"
	return &domain.ReportConfig{
		Template: &domain.ReportTemplate{
			ID:        "template-uuid",
			Code:      "sales_report",
			Name:      "Sales Report",
			BaseTable: "orders",
		},
		Joins: []domain.ReportJoin{
			{
				JoinType:       "INNER",
				TableName:      "users",
				Alias:          "u",
				OnLeftTable:    "orders",
				OnLeftColumn:   "user_id",
				OnRightTable:   "u",
				OnRightColumn:  "id",
				JoinOrder:      1,
			},
		},
		Columns: []domain.ReportColumn{
			{
				TableAlias:   "orders",
				ColumnName:   "id",
				Alias:        "order_id",
				DisplayName:  "Order ID",
				DataType:     "number",
				IsSelectable: true,
				IsFilterable: true,
				IsSortable:   true,
				IsGroupable:  true,
			},
			{
				TableAlias:   "orders",
				ColumnName:   "status",
				Alias:        "status",
				DisplayName:  "Status",
				DataType:     "string",
				IsSelectable: true,
				IsFilterable: true,
				IsSortable:   true,
				IsGroupable:  true,
			},
			{
				TableAlias:   "u",
				ColumnName:   "name",
				Alias:        "customer_name",
				DisplayName:  "Customer Name",
				DataType:     "string",
				IsSelectable: true,
				IsFilterable: true,
				IsSortable:   true,
				IsGroupable:  true,
			},
			{
				TableAlias:      "orders",
				ColumnName:      "total_amount",
				Alias:           "revenue",
				DisplayName:     "Revenue",
				DataType:        "number",
				AggregationFunc: &aggSum,
				IsSelectable:    true,
				IsFilterable:    false,
				IsSortable:      true,
				IsGroupable:     false,
			},
		},
	}
}

func TestBuildQuery_BasicSelect(t *testing.T) {
	config := getMockConfig()
	req := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id", "customer_name"},
		Pagination: domain.PaginationRequest{
			Limit:  10,
			Offset: 0,
		},
	}

	dataSQL, args, countSQL, _, err := BuildQuery(config, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify Select Clause
	if !strings.Contains(dataSQL, "orders.id AS order_id") {
		t.Errorf("expected SELECT clause to project orders.id. Query: %s", dataSQL)
	}
	if !strings.Contains(dataSQL, "u.name AS customer_name") {
		t.Errorf("expected SELECT clause to project u.name. Query: %s", dataSQL)
	}
	// Verify Join
	if !strings.Contains(dataSQL, "INNER JOIN users AS u ON orders.user_id = u.id") {
		t.Errorf("expected INNER JOIN statement. Query: %s", dataSQL)
	}
	// Verify pagination
	if !strings.Contains(dataSQL, "LIMIT $1") {
		t.Errorf("expected LIMIT placeholder. Query: %s", dataSQL)
	}
	if len(args) != 1 || args[0] != 10 {
		t.Errorf("expected args to contain Limit = 10, got: %v", args)
	}

	// Count wrapper check
	if !strings.Contains(countSQL, "SELECT COUNT(*)") {
		t.Errorf("expected count query wrapper, got: %s", countSQL)
	}
}

func TestBuildQuery_WithFilters(t *testing.T) {
	config := getMockConfig()
	req := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id", "status"},
		Filters: []domain.FilterRequest{
			{
				ColumnAlias: "status",
				Operator:    domain.OpEquals,
				Values:      []string{"COMPLETED"},
			},
			{
				ColumnAlias: "order_id",
				Operator:    domain.OpBetween,
				Values:      []string{"100", "200"},
			},
		},
	}

	dataSQL, args, _, _, err := BuildQuery(config, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(dataSQL, "orders.status = $1") {
		t.Errorf("expected status filter, got query: %s", dataSQL)
	}
	if !strings.Contains(dataSQL, "orders.id BETWEEN $2 AND $3") {
		t.Errorf("expected order_id between filter, got query: %s", dataSQL)
	}

	expectedArgs := []interface{}{"COMPLETED", "100", "200"}
	if len(args) != len(expectedArgs) {
		t.Fatalf("expected %d args, got %d. Args: %v", len(expectedArgs), len(args), args)
	}

	for i, arg := range args {
		if arg != expectedArgs[i] {
			t.Errorf("arg %d: expected %v, got %v", i, expectedArgs[i], arg)
		}
	}
}

func TestBuildQuery_AggregationGrouping(t *testing.T) {
	config := getMockConfig()
	req := domain.ReportDataRequest{
		SelectedColumns: []string{"customer_name", "revenue"},
	}

	dataSQL, _, _, _, err := BuildQuery(config, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Aggregation function test
	if !strings.Contains(dataSQL, "SUM(orders.total_amount) AS revenue") {
		t.Errorf("expected SUM aggregate, got: %s", dataSQL)
	}
	// Group By clause test
	if !strings.Contains(dataSQL, "GROUP BY u.name") {
		t.Errorf("expected GROUP BY u.name, got: %s", dataSQL)
	}
	if strings.Contains(dataSQL, "GROUP BY orders.total_amount") {
		t.Errorf("did not expect aggregated columns in GROUP BY clause. Query: %s", dataSQL)
	}
}

func TestBuildQuery_SecuritySanitization(t *testing.T) {
	config := getMockConfig()

	// Inject unsafe base table identifier
	config.Template.BaseTable = "orders; DROP TABLE users; --"

	req := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id"},
	}

	_, _, _, _, err := BuildQuery(config, req)
	if err == nil {
		t.Fatal("expected failure on unsafe base table identifier, got success")
	}

	if !strings.Contains(err.Error(), "invalid base table identifier") {
		t.Errorf("expected invalid base table error message, got: %v", err)
	}
}

func TestBuildQuery_SchemaQualifiedName(t *testing.T) {
	config := getMockConfig()
	config.Template.BaseTable = "report.orders"
	config.Joins[0].TableName = "report.users"

	req := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id"},
	}

	dataSQL, _, _, _, err := BuildQuery(config, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(dataSQL, "FROM report.orders") {
		t.Errorf("expected FROM clause to query report.orders, got: %s", dataSQL)
	}
	if !strings.Contains(dataSQL, "INNER JOIN report.users") {
		t.Errorf("expected JOIN clause to query report.users, got: %s", dataSQL)
	}

	// Test invalid schema qualification (double dot)
	config.Template.BaseTable = "report.schema.orders"
	_, _, _, _, err = BuildQuery(config, req)
	if err == nil {
		t.Fatal("expected failure on double dot table identifier, got success")
	}
}

func TestBuildQuery_OrderByAndInOperator(t *testing.T) {
	config := getMockConfig()
	req := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id", "status"},
		Filters: []domain.FilterRequest{
			{
				ColumnAlias: "status",
				Operator:    domain.OpIn,
				Values:      []string{"COMPLETED", "PENDING", "SHIPPED"},
			},
		},
		Sort: []domain.SortRequest{
			{
				ColumnAlias: "order_id",
				Direction:   "DESC",
			},
		},
	}

	dataSQL, args, _, _, err := BuildQuery(config, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify IN clause
	if !strings.Contains(dataSQL, "orders.status IN ($1, $2, $3)") {
		t.Errorf("expected IN clause, got query: %s", dataSQL)
	}

	// Verify ORDER BY clause
	if !strings.Contains(dataSQL, "ORDER BY orders.id DESC") {
		t.Errorf("expected ORDER BY clause, got query: %s", dataSQL)
	}

	expectedArgs := []interface{}{"COMPLETED", "PENDING", "SHIPPED"}
	if len(args) != len(expectedArgs) {
		t.Fatalf("expected %d args, got %d", len(expectedArgs), len(args))
	}
}

