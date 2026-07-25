package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reporting-service/domain"
	"testing"

	"github.com/go-chi/chi/v5"
)

type mockReportService struct {
	domain.ReportService
}

func (m *mockReportService) ListTemplates(ctx context.Context) ([]domain.ReportTemplate, error) {
	return nil, nil
}

func (m *mockReportService) GetReportData(ctx context.Context, code string, req domain.ReportDataRequest) (*domain.ReportResponse, error) {
	return &domain.ReportResponse{
		Metadata: domain.ReportResponseMetadata{
			TotalRecords: 1,
		},
		Data: []map[string]interface{}{
			{"order_id": 1, "status": "COMPLETED"},
		},
	}, nil
}

func (m *mockReportService) ExportReport(ctx context.Context, code string, req domain.ReportDataRequest, format string) ([]byte, string, error) {
	return nil, "", nil
}

func TestGetReportDataHandler(t *testing.T) {
	mockService := &mockReportService{}
	handler := NewReportHandler(mockService)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	reqBody := domain.ReportDataRequest{
		SelectedColumns: []string{"order_id", "status"},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/api/v1/reports/sales_report/data", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp domain.ReportResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if len(resp.Data) == 0 {
		t.Fatalf("expected data in response, got empty")
	}

	row := resp.Data[0]
	if row["status"] != "COMPLETED" {
		t.Errorf("expected status COMPLETED, got %v", row["status"])
	}
}

func TestListTemplatesHandler(t *testing.T) {
	mockService := &mockReportService{}
	handler := NewReportHandler(mockService)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest("GET", "/api/v1/reports", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestExportReportHandler(t *testing.T) {
	mockService := &mockReportService{}
	handler := NewReportHandler(mockService)
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest("POST", "/api/v1/reports/sales_report/export?format=csv", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	contentDisposition := w.Header().Get("Content-Disposition")
	if contentDisposition == "" {
		t.Errorf("expected Content-Disposition header")
	}
}

