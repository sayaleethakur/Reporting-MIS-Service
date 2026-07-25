package service

import (
	"reporting-service/domain"
	"testing"
)

func TestCSVStreamWriter(t *testing.T) {
	columns := []domain.ReportColumn{
		{DisplayName: "Order ID", Alias: "order_id"},
		{DisplayName: "Status", Alias: "status"},
		{DisplayName: "Amount", Alias: "amount"},
	}

	writer := NewCSVStreamWriter(columns)

	row1 := map[string]interface{}{
		"order_id": 1,
		"status":   "COMPLETED",
		"amount":   150.50,
	}
	if err := writer.WriteRow(row1); err != nil {
		t.Fatalf("unexpected error writing row 1: %v", err)
	}

	row2 := map[string]interface{}{
		"order_id": 2,
		"status":   "PENDING",
		"amount":   20.00,
	}
	if err := writer.WriteRow(row2); err != nil {
		t.Fatalf("unexpected error writing row 2: %v", err)
	}

	bytes := writer.Bytes()
	expectedCSV := "Order ID,Status,Amount\n1,COMPLETED,150.5\n2,PENDING,20\n"
	if string(bytes) != expectedCSV {
		t.Errorf("expected CSV:\n%s\ngot:\n%s", expectedCSV, string(bytes))
	}
}

func TestExcelStreamWriter(t *testing.T) {
	columns := []domain.ReportColumn{
		{DisplayName: "Order ID", Alias: "order_id"},
		{DisplayName: "Status", Alias: "status"},
		{DisplayName: "Amount", Alias: "amount"},
	}

	writer, err := NewExcelStreamWriter(columns, 100)
	if err != nil {
		t.Fatalf("unexpected error creating Excel writer: %v", err)
	}

	row1 := map[string]interface{}{
		"order_id": 1,
		"status":   "COMPLETED",
		"amount":   150.50,
	}
	if err := writer.WriteRow(row1); err != nil {
		t.Fatalf("unexpected error writing excel row 1: %v", err)
	}

	row2 := map[string]interface{}{
		"order_id": 2,
		"status":   "PENDING",
		"amount":   20.00,
	}
	if err := writer.WriteRow(row2); err != nil {
		t.Fatalf("unexpected error writing excel row 2: %v", err)
	}

	bytes, err := writer.Close()
	if err != nil {
		t.Fatalf("unexpected error closing excel writer: %v", err)
	}

	if len(bytes) == 0 {
		t.Errorf("expected excel bytes, got empty")
	}
}
