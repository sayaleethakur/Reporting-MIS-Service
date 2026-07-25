package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"reporting-service/domain"

	"github.com/go-chi/chi/v5"
)

type ReportHandler struct {
	service domain.ReportService
}

// NewReportHandler creates a new handler instance.
func NewReportHandler(service domain.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

// RegisterRoutes hooks the endpoints to the Chi router instance.
func (h *ReportHandler) RegisterRoutes(r chi.Router) {
	r.Use(RequestLogger)

	r.Route("/api/v1/reports", func(r chi.Router) {
		r.Get("/", h.ListTemplates)
		r.Post("/{code}/data", h.GetReportData)
		r.Post("/{code}/export", h.ExportReport)
	})
}

// ErrorResponse represents the standardized JSON structure for API errors.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func sendError(w http.ResponseWriter, status int, err string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(ErrorResponse{
		Error:   err,
		Message: message,
	})
}

// ListTemplates handles GET /api/v1/reports
func (h *ReportHandler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := h.service.ListTemplates(r.Context())
	if err != nil {
		sendError(w, http.StatusInternalServerError, "Internal Server Error", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(templates)
}

// GetReportData handles POST /api/v1/reports/{code}/data
func (h *ReportHandler) GetReportData(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		sendError(w, http.StatusBadRequest, "Bad Request", "Missing report code parameter")
		return
	}

	var req domain.ReportDataRequest
	// Check if body is empty, if not decode it
	if r.Body != nil && r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, http.StatusBadRequest, "Bad Request", "Invalid JSON payload: "+err.Error())
			return
		}
	}

	// Apply robust query default paginations if unspecified
	if req.Pagination.Limit <= 0 {
		req.Pagination.Limit = 20
	}
	if req.Pagination.Limit > 1000 {
		req.Pagination.Limit = 1000 // ceiling limit safety
	}
	if req.Pagination.Offset < 0 {
		req.Pagination.Offset = 0
	}

	resp, err := h.service.GetReportData(r.Context(), code, req)
	if err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "not found") {
			sendError(w, http.StatusNotFound, "Not Found", errStr)
		} else if strings.Contains(errStr, "invalid") || strings.Contains(errStr, "unsupported") || strings.Contains(errStr, "requires") {
			sendError(w, http.StatusBadRequest, "Bad Request", errStr)
		} else {
			sendError(w, http.StatusInternalServerError, "Internal Server Error", errStr)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// ExportReport handles POST /api/v1/reports/{code}/export?format={csv|xlsx}
func (h *ReportHandler) ExportReport(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if code == "" {
		sendError(w, http.StatusBadRequest, "Bad Request", "Missing report code parameter")
		return
	}

	format := r.URL.Query().Get("format")
	if format == "" {
		format = "csv" // default to CSV
	}

	var req domain.ReportDataRequest
	// Decode request body if filters are supplied
	if r.Body != nil && r.ContentLength > 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			sendError(w, http.StatusBadRequest, "Bad Request", "Invalid JSON payload: "+err.Error())
			return
		}
	}

	bytes, contentType, err := h.service.ExportReport(r.Context(), code, req, format)
	if err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "not found") {
			sendError(w, http.StatusNotFound, "Not Found", errStr)
		} else if strings.Contains(errStr, "invalid") || strings.Contains(errStr, "unsupported") {
			sendError(w, http.StatusBadRequest, "Bad Request", errStr)
		} else {
			sendError(w, http.StatusInternalServerError, "Internal Server Error", errStr)
		}
		return
	}

	// Prepare dynamic filename for downloading
	filename := fmt.Sprintf("report_%s_%d.%s", code, time.Now().Unix(), format)

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(bytes)
}
