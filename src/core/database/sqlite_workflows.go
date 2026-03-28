package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

func scanWorkflow(row interface {
	Scan(dest ...interface{}) error
}) (*AgentWorkflow, error) {
	var w AgentWorkflow
	var srcSvc, tgtSvc sql.NullInt64
	var allowedJSON sql.NullString
	var lastRun sql.NullTime
	var lastStatus, lastErr sql.NullString
	var enInt int

	err := row.Scan(
		&w.ID,
		&w.Name,
		&w.Description,
		&enInt,
		&srcSvc,
		&tgtSvc,
		&w.Trigger,
		&w.RunInterval,
		&w.SystemPrompt,
		&w.UserPromptTemplate,
		&allowedJSON,
		&lastRun,
		&lastStatus,
		&lastErr,
		&w.CreatedAt,
		&w.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	w.Enabled = enInt != 0
	if srcSvc.Valid {
		v := srcSvc.Int64
		w.SourceServiceID = &v
	}
	if tgtSvc.Valid {
		v := tgtSvc.Int64
		w.TargetServiceID = &v
	}
	if allowedJSON.Valid && allowedJSON.String != "" {
		if err := json.Unmarshal([]byte(allowedJSON.String), &w.AllowedServiceIDs); err != nil {
			w.AllowedServiceIDs = nil
		}
	}
	if lastRun.Valid {
		t := lastRun.Time
		w.LastRunAt = &t
	}
	if lastStatus.Valid {
		w.LastRunStatus = lastStatus.String
	}
	if lastErr.Valid {
		w.LastRunError = lastErr.String
	}
	return &w, nil
}

// ListAgentWorkflows returns all workflows ordered by name.
func (s *SQLiteStore) ListAgentWorkflows() ([]AgentWorkflow, error) {
	rows, err := s.db.Query(`
		SELECT id, name, description, enabled, source_service_id, target_service_id,
			trigger, run_interval, system_prompt, user_prompt_template, allowed_service_ids,
			last_run_at, last_run_status, last_run_error, created_at, updated_at
		FROM agent_workflows ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list agent_workflows: %w", err)
	}
	defer rows.Close()

	var out []AgentWorkflow
	for rows.Next() {
		w, err := scanWorkflow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

// GetAgentWorkflowByID returns one workflow or nil.
func (s *SQLiteStore) GetAgentWorkflowByID(id int64) (*AgentWorkflow, error) {
	row := s.db.QueryRow(`
		SELECT id, name, description, enabled, source_service_id, target_service_id,
			trigger, run_interval, system_prompt, user_prompt_template, allowed_service_ids,
			last_run_at, last_run_status, last_run_error, created_at, updated_at
		FROM agent_workflows WHERE id = ?`, id)
	w, err := scanWorkflow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get agent_workflow: %w", err)
	}
	return w, nil
}

// CreateAgentWorkflow inserts a new row; w.ID is set on success.
func (s *SQLiteStore) CreateAgentWorkflow(w *AgentWorkflow) error {
	allowedJSON, err := marshalAllowedIDs(w.AllowedServiceIDs)
	if err != nil {
		return err
	}
	now := time.Now()
	w.CreatedAt = now
	w.UpdatedAt = now
	if w.RunInterval == "" {
		w.RunInterval = "1h"
	}
	if w.Trigger == "" {
		w.Trigger = "manual"
	}

	res, err := s.db.Exec(`
		INSERT INTO agent_workflows (
			name, description, enabled, source_service_id, target_service_id,
			trigger, run_interval, system_prompt, user_prompt_template, allowed_service_ids,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		w.Name, w.Description, w.Enabled, nullableInt64(w.SourceServiceID), nullableInt64(w.TargetServiceID),
		w.Trigger, w.RunInterval, w.SystemPrompt, w.UserPromptTemplate, allowedJSON,
		w.CreatedAt, w.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert agent_workflow: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("last insert id: %w", err)
	}
	w.ID = id
	return nil
}

// UpdateAgentWorkflow updates an existing workflow by ID.
func (s *SQLiteStore) UpdateAgentWorkflow(w *AgentWorkflow) error {
	allowedJSON, err := marshalAllowedIDs(w.AllowedServiceIDs)
	if err != nil {
		return err
	}
	w.UpdatedAt = time.Now()
	if w.RunInterval == "" {
		w.RunInterval = "1h"
	}
	if w.Trigger == "" {
		w.Trigger = "manual"
	}

	_, err = s.db.Exec(`
		UPDATE agent_workflows SET
			name = ?, description = ?, enabled = ?, source_service_id = ?, target_service_id = ?,
			trigger = ?, run_interval = ?, system_prompt = ?, user_prompt_template = ?, allowed_service_ids = ?,
			updated_at = ?
		WHERE id = ?`,
		w.Name, w.Description, w.Enabled, nullableInt64(w.SourceServiceID), nullableInt64(w.TargetServiceID),
		w.Trigger, w.RunInterval, w.SystemPrompt, w.UserPromptTemplate, allowedJSON,
		w.UpdatedAt, w.ID,
	)
	if err != nil {
		return fmt.Errorf("update agent_workflow: %w", err)
	}
	return nil
}

// DeleteAgentWorkflow removes a workflow by ID.
func (s *SQLiteStore) DeleteAgentWorkflow(id int64) error {
	_, err := s.db.Exec(`DELETE FROM agent_workflows WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete agent_workflow: %w", err)
	}
	return nil
}

// ListAgentWorkflowsForScheduling returns enabled workflows with trigger=interval (periodic runner).
func (s *SQLiteStore) ListAgentWorkflowsForScheduling() ([]AgentWorkflow, error) {
	rows, err := s.db.Query(`
		SELECT id, name, description, enabled, source_service_id, target_service_id,
			trigger, run_interval, system_prompt, user_prompt_template, allowed_service_ids,
			last_run_at, last_run_status, last_run_error, created_at, updated_at
		FROM agent_workflows
		WHERE enabled = 1 AND trigger = 'interval'`)
	if err != nil {
		return nil, fmt.Errorf("list agent_workflows scheduling: %w", err)
	}
	defer rows.Close()

	var out []AgentWorkflow
	for rows.Next() {
		w, err := scanWorkflow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

// ListAgentWorkflowsAfterFetchForService returns enabled after_fetch workflows scoped to this service (or any).
func (s *SQLiteStore) ListAgentWorkflowsAfterFetchForService(serviceID int64) ([]AgentWorkflow, error) {
	rows, err := s.db.Query(`
		SELECT id, name, description, enabled, source_service_id, target_service_id,
			trigger, run_interval, system_prompt, user_prompt_template, allowed_service_ids,
			last_run_at, last_run_status, last_run_error, created_at, updated_at
		FROM agent_workflows
		WHERE enabled = 1 AND trigger = 'after_fetch'
		  AND (source_service_id IS NULL OR source_service_id = ?)`, serviceID)
	if err != nil {
		return nil, fmt.Errorf("list agent_workflows after_fetch: %w", err)
	}
	defer rows.Close()

	var out []AgentWorkflow
	for rows.Next() {
		w, err := scanWorkflow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

// UpdateAgentWorkflowLastRun persists run outcome.
func (s *SQLiteStore) UpdateAgentWorkflowLastRun(id int64, lastRunAt time.Time, status, errMsg string) error {
	_, err := s.db.Exec(`
		UPDATE agent_workflows SET
			last_run_at = ?, last_run_status = ?, last_run_error = ?, updated_at = ?
		WHERE id = ?`,
		lastRunAt, status, errMsg, time.Now(), id,
	)
	if err != nil {
		return fmt.Errorf("update agent_workflow last run: %w", err)
	}
	return nil
}

func marshalAllowedIDs(ids []int64) (sql.NullString, error) {
	if len(ids) == 0 {
		return sql.NullString{}, nil
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: string(b), Valid: true}, nil
}

func nullableInt64(p *int64) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *p, Valid: true}
}
