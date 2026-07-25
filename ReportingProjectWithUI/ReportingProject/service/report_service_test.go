package service

import (
	"context"
	"reporting-service/domain"
	"testing"
)

type mockReportRepository struct{}

func (m *mockReportRepository) ListTemplates(ctx context.Context) ([]domain.ReportTemplate, error) {
	return []domain.ReportTemplate{{Code: "sales"}}, nil
}

func (m *mockReportRepository) GetTemplateByCode(ctx context.Context, code string) (*domain.ReportTemplate, error) {
	if code == "sales" {
		return &domain.ReportTemplate{ID: "1", Code: "sales", BaseTable: "orders"}, nil
	}
	return nil, nil
}

func (m *mockReportRepository) GetJoinsByTemplateID(ctx context.Context, templateID string) ([]domain.ReportJoin, error) {
	return nil, nil
}

func (m *mockReportRepository) GetColumnsByTemplateID(ctx context.Context, templateID string) ([]domain.ReportColumn, error) {
	return []domain.ReportColumn{
		{Alias: "order_id", TableAlias: "orders", ColumnName: "id", DataType: "number", IsSelectable: true},
	}, nil
}

func (m *mockReportRepository) ExecuteQuery(ctx context.Context, query string, args []interface{}) ([]map[string]interface{}, error) {
	return []map[string]interface{}{{"order_id": 1}}, nil
}

func (m *mockReportRepository) ExecuteCountQuery(ctx context.Context, query string, args []interface{}) (int64, error) {
	return 1, nil
}

func TestGetReportData(t *testing.T) {
	repo := &mockReportRepository{}
	service := NewReportService(repo)

	req := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id"},
	}

	resp, err := service.GetReportData(context.Background(), "sales", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.Metadata.TotalRecords != 1 {
		t.Errorf("expected 1 total record, got %d", resp.Metadata.TotalRecords)
	}

	if len(resp.Data) == 0 {
		t.Fatalf("expected data to be returned")
	}

	if resp.Data[0]["order_id"] != 1 {
		t.Errorf("expected order_id to be 1, got %v", resp.Data[0]["order_id"])
	}
}
