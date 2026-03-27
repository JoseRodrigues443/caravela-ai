package api

import (
	"fmt"
	"net/http"
	"strconv"

	"caravela-ai/src/pkg/applog"
)

// GetDevLogs handles GET /api/dev/logs
//
// Query parameters:
//   - bytes: max tail size in bytes when not using line mode (default 512KiB, capped at 4MiB)
//   - lines: if > 0, return the last N lines instead of a byte tail (capped at 50k lines)
//   - max_read: when using lines, max bytes to scan from EOF (default 2MiB, capped at 4MiB)
func (h *Handler) GetDevLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lines, err := applog.ParseTailLines(q.Get("lines"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid lines: "+err.Error())
		return
	}
	maxBytes, err := applog.ParseTailBytes(q.Get("bytes"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid bytes: "+err.Error())
		return
	}
	maxRead, err := parseTailMaxRead(q.Get("max_read"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid max_read: "+err.Error())
		return
	}

	var data []byte
	var truncated bool
	if lines > 0 {
		data, truncated, err = applog.ReadTailLines(lines, maxRead)
	} else {
		data, truncated, err = applog.ReadTail(maxBytes)
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to read logs: "+err.Error())
		return
	}

	totalBytes, err := applog.TotalLogBytes()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to stat log files: "+err.Error())
		return
	}

	logs := string(data)
	if logs == "" && totalBytes == 0 {
		logs = "No logs available yet. Make sure the server has created " + applog.DefaultFilename + "."
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"logs":        logs,
		"truncated":   truncated,
		"total_bytes": totalBytes,
	})
}

func parseTailMaxRead(s string) (int64, error) {
	if s == "" {
		return applog.MaxReadForLines, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, fmt.Errorf("must be non-negative")
	}
	if n == 0 {
		return applog.MaxReadForLines, nil
	}
	return n, nil
}

// DeleteDevLogs handles DELETE /api/dev/logs — removes the active log and rotated backups, then recreates an empty log.
func (h *Handler) DeleteDevLogs(w http.ResponseWriter, r *http.Request) {
	if err := applog.Clear(); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to clear logs: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"message": "Log files deleted."})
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
