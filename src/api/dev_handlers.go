package api

import (
	"net/http"
	"os"
)

// GetDevLogs handles GET /api/dev/logs
func (h *Handler) GetDevLogs(w http.ResponseWriter, r *http.Request) {
	logFile := "caravela-ai.log"
	data, err := os.ReadFile(logFile)
	if err != nil {
		if os.IsNotExist(err) {
			respondJSON(w, http.StatusOK, map[string]string{"logs": "No logs available yet. Make sure caravela-ai.log is created."})
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to read logs: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"logs": string(data),
	})
}

// GetDevTables handles GET /api/dev/tables
func (h *Handler) GetDevTables(w http.ResponseWriter, r *http.Request) {
	tables, err := h.store.GetTables()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get tables: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"tables": tables,
	})
}

// GetDevTableData handles GET /api/dev/dataset/{table}
func (h *Handler) GetDevTableData(w http.ResponseWriter, r *http.Request) {
	tableName := r.PathValue("table")
	if tableName == "" {
		respondError(w, http.StatusBadRequest, "Table name is required")
		return
	}

	limit, offset := parsePagination(r)

	filters := make(map[string]string)
	if t := r.URL.Query().Get("type"); t != "" {
		filters["type"] = t
	}
	if s := r.URL.Query().Get("source"); s != "" {
		filters["source"] = s
	}
	if after := r.URL.Query().Get("created_at_after"); after != "" {
		filters["created_at_after"] = after
	}
	if before := r.URL.Query().Get("created_at_before"); before != "" {
		filters["created_at_before"] = before
	}

	data, err := h.store.GetTableData(tableName, limit, offset, filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to get table data: "+err.Error())
		return
	}

	total, err := h.store.GetTableDataCount(tableName, filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to count table data: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"data":   data,
		"limit":  limit,
		"offset": offset,
		"count":  len(data),
		"total":  total,
	})
}
