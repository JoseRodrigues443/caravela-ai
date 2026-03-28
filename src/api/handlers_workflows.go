package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"caravela-ai/src/ai"
	"caravela-ai/src/core/database"
	"caravela-ai/src/integrations"
	"caravela-ai/src/scheduler"
)

const (
	workflowTriggerManual     = "manual"
	workflowTriggerInterval   = "interval"
	workflowTriggerAfterFetch = "after_fetch"
)

var workflowRunGate sync.Map // int64 workflow id -> struct{} while running

// --- HTTP ---

// ListWorkflows handles GET /api/workflows
func (h *Handler) ListWorkflows(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	list, err := h.store.ListAgentWorkflows()
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"workflows": list})
}

// CreateWorkflow handles POST /api/workflows
func (h *Handler) CreateWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body database.AgentWorkflow
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := normalizeWorkflowTrigger(&body); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.store.CreateAgentWorkflow(&body); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, body)
}

// GetWorkflow handles GET /api/workflows/{id}
func (h *Handler) GetWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	wf, err := h.store.GetAgentWorkflowByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if wf == nil {
		respondError(w, http.StatusNotFound, "workflow not found")
		return
	}
	respondJSON(w, http.StatusOK, wf)
}

// UpdateWorkflow handles PUT /api/workflows/{id}
func (h *Handler) UpdateWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	existing, err := h.store.GetAgentWorkflowByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if existing == nil {
		respondError(w, http.StatusNotFound, "workflow not found")
		return
	}
	var body database.AgentWorkflow
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	body.ID = id
	body.CreatedAt = existing.CreatedAt
	if strings.TrimSpace(body.Name) == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := normalizeWorkflowTrigger(&body); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.store.UpdateAgentWorkflow(&body); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, &body)
}

// DeleteWorkflow handles DELETE /api/workflows/{id}
func (h *Handler) DeleteWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.store.DeleteAgentWorkflow(id); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RunWorkflow handles POST /api/workflows/{id}/run
func (h *Handler) RunWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	wf, err := h.store.GetAgentWorkflowByID(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if wf == nil {
		respondError(w, http.StatusNotFound, "workflow not found")
		return
	}
	if !wf.Enabled {
		respondError(w, http.StatusBadRequest, "workflow is disabled")
		return
	}

	result, err := h.executeAgentWorkflow(r.Context(), wf, "manual")
	if err != nil {
		if strings.Contains(err.Error(), "AI features are disabled") || strings.Contains(err.Error(), "disabled") {
			respondError(w, http.StatusForbidden, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, result)
}

func normalizeWorkflowTrigger(w *database.AgentWorkflow) error {
	switch w.Trigger {
	case "":
		w.Trigger = workflowTriggerManual
	case workflowTriggerManual, workflowTriggerInterval, workflowTriggerAfterFetch:
	default:
		return fmt.Errorf("trigger must be %q, %q, or %q", workflowTriggerManual, workflowTriggerInterval, workflowTriggerAfterFetch)
	}
	if w.RunInterval == "" {
		w.RunInterval = "1h"
	}
	return nil
}

// --- Execution ---

// WorkflowExecutionResult is returned from POST /api/workflows/{id}/run.
type WorkflowExecutionResult struct {
	WorkflowID int64 `json:"workflow_id"`
	Status     string `json:"status"` // success | partial | error
	Reasoning  string `json:"reasoning,omitempty"`
	Actions    []workflowActionOutcome `json:"actions"`
	Error      string `json:"error,omitempty"`
}

type workflowActionOutcome struct {
	ServiceID int64                      `json:"service_id"`
	ActionID  string                     `json:"action_id"`
	Params    map[string]interface{}     `json:"params,omitempty"`
	Result    *integrations.ActionResult `json:"result,omitempty"`
	Skipped   string                     `json:"skipped,omitempty"`
}

type workflowAIPlan struct {
	Reasoning string              `json:"reasoning"`
	Actions   []workflowAIAction  `json:"actions"`
}

type workflowAIAction struct {
	ServiceID int64                  `json:"service_id"`
	ActionID  string                 `json:"action_id"`
	Params    map[string]interface{} `json:"params"`
}

func (h *Handler) executeAgentWorkflow(ctx context.Context, wf *database.AgentWorkflow, reason string) (*WorkflowExecutionResult, error) {
	if _, loaded := workflowRunGate.LoadOrStore(wf.ID, struct{}{}); loaded {
		return nil, fmt.Errorf("workflow %d is already running", wf.ID)
	}
	defer workflowRunGate.Delete(wf.ID)

	catalog, err := h.buildWorkflowActionCatalog(wf)
	if err != nil {
		return nil, err
	}
	contextBlock := h.buildWorkflowContextBlock(wf)

	sys := wf.SystemPrompt
	if strings.TrimSpace(sys) == "" {
		sys = defaultWorkflowSystemPrompt()
	}
	userTpl := wf.UserPromptTemplate
	if strings.TrimSpace(userTpl) == "" {
		userTpl = "Using the context below, output a JSON plan. Context:\n\n{{context}}\n\nCatalog:\n{{catalog}}"
	}
	user := replaceWorkflowPlaceholders(userTpl, wf, contextBlock, catalog)

	req := &ai.CompletionRequest{
		Model:       "",
		Messages:    []ai.Message{{Role: "system", Content: sys}, {Role: "user", Content: user}},
		Temperature: 0.2,
		MaxTokens:   2000,
		Format:      "json",
	}

	runCtx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()

	resp, err := h.aiHandler.CompleteInternal(runCtx, req)
	if err != nil {
		_ = h.store.UpdateAgentWorkflowLastRun(wf.ID, time.Now(), "error", err.Error())
		return nil, err
	}

	plan, perr := parseWorkflowAIPlan(resp.Content)
	if perr != nil {
		msg := perr.Error()
		_ = h.store.UpdateAgentWorkflowLastRun(wf.ID, time.Now(), "error", msg)
		return &WorkflowExecutionResult{
			WorkflowID: wf.ID,
			Status:     "error",
			Error:      msg,
		}, nil
	}

	out := &WorkflowExecutionResult{
		WorkflowID: wf.ID,
		Reasoning:  plan.Reasoning,
		Status:     "success",
	}

	var execErrs []string
	for _, step := range plan.Actions {
		item := workflowActionOutcome{
			ServiceID: step.ServiceID,
			ActionID:  strings.TrimSpace(step.ActionID),
			Params:    step.Params,
		}
		if item.Params == nil {
			item.Params = map[string]interface{}{}
		}
		if item.ActionID == "" {
			item.Skipped = "empty action_id"
			out.Actions = append(out.Actions, item)
			continue
		}
		if !h.workflowServiceAllowed(wf, item.ServiceID) {
			item.Skipped = "service not allowed for this workflow"
			execErrs = append(execErrs, fmt.Sprintf("service %d not allowed", item.ServiceID))
			out.Actions = append(out.Actions, item)
			continue
		}
		svc, err := h.store.GetServiceByID(item.ServiceID)
		if err != nil || svc == nil || !svc.Active {
			item.Skipped = "service not found or inactive"
			execErrs = append(execErrs, fmt.Sprintf("service %d unavailable", item.ServiceID))
			out.Actions = append(out.Actions, item)
			continue
		}
		integ, err := h.buildConfiguredIntegrationForService(svc)
		if err != nil {
			item.Skipped = err.Error()
			execErrs = append(execErrs, item.Skipped)
			out.Actions = append(out.Actions, item)
			continue
		}
		if !workflowActionExists(integ, item.ActionID) {
			item.Skipped = "unknown action for integration"
			execErrs = append(execErrs, fmt.Sprintf("action %q on service %d", item.ActionID, item.ServiceID))
			out.Actions = append(out.Actions, item)
			continue
		}
		res, err := integ.ExecuteAction(runCtx, item.ActionID, item.Params)
		if err != nil {
			item.Skipped = err.Error()
			execErrs = append(execErrs, item.Skipped)
			out.Actions = append(out.Actions, item)
			continue
		}
		item.Result = res
		out.Actions = append(out.Actions, item)
		if res != nil && !res.Success {
			execErrs = append(execErrs, fmt.Sprintf("%s: %s", item.ActionID, res.Error))
		}
	}

	if len(execErrs) > 0 {
		out.Status = "partial"
		if len(plan.Actions) == 0 || len(out.Actions) == len(execErrs) {
			out.Status = "error"
		}
		out.Error = strings.Join(execErrs, "; ")
	}

	lastErr := ""
	st := out.Status
	if st == "error" && out.Error != "" {
		lastErr = out.Error
	} else if st == "partial" {
		lastErr = out.Error
	}
	_ = h.store.UpdateAgentWorkflowLastRun(wf.ID, time.Now(), st, lastErr)

	log.Printf("workflow %d (%s) run reason=%s actions=%d status=%s", wf.ID, wf.Name, reason, len(out.Actions), out.Status)
	return out, nil
}

func workflowActionExists(integ integrations.Integration, actionID string) bool {
	for _, a := range integ.GetActions() {
		if a.ID == actionID {
			return true
		}
	}
	return false
}

func (h *Handler) workflowServiceAllowed(wf *database.AgentWorkflow, serviceID int64) bool {
	if len(wf.AllowedServiceIDs) == 0 {
		svc, err := h.store.GetServiceByID(serviceID)
		return err == nil && svc != nil && svc.Active
	}
	for _, id := range wf.AllowedServiceIDs {
		if id == serviceID {
			return true
		}
	}
	return false
}

func (h *Handler) buildWorkflowActionCatalog(wf *database.AgentWorkflow) (string, error) {
	services, err := h.store.GetServices()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("Allowed integrations and actions (use exact service_id and action_id):\n")
	for _, svc := range services {
		if !svc.Active {
			continue
		}
		if len(wf.AllowedServiceIDs) > 0 {
			allowed := false
			for _, id := range wf.AllowedServiceIDs {
				if id == svc.ID {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}
		integ, err := h.buildConfiguredIntegrationForService(&svc)
		if err != nil {
			b.WriteString(fmt.Sprintf("- service_id %d (%s, type=%s): <config error: %v>\n", svc.ID, svc.Name, svc.Type, err))
			continue
		}
		b.WriteString(fmt.Sprintf("- service_id %d — %s (type=%s)\n", svc.ID, svc.Name, svc.Type))
		for _, a := range integ.GetActions() {
			b.WriteString(fmt.Sprintf("    action_id %q — %s\n", a.ID, a.Name))
		}
	}
	return b.String(), nil
}

func (h *Handler) buildWorkflowContextBlock(wf *database.AgentWorkflow) string {
	var b strings.Builder
	if wf.SourceServiceID != nil {
		if s, _ := h.store.GetServiceByID(*wf.SourceServiceID); s != nil {
			b.WriteString(fmt.Sprintf("Primary source service: %s (%s), id=%d\n", s.Name, s.Type, s.ID))
		}
	}
	if wf.TargetServiceID != nil {
		if s, _ := h.store.GetServiceByID(*wf.TargetServiceID); s != nil {
			b.WriteString(fmt.Sprintf("Primary target service: %s (%s), id=%d\n", s.Name, s.Type, s.ID))
		}
	}

	prs, err := h.repo.GetAllPullRequests(12, 0)
	if err == nil && len(prs) > 0 {
		b.WriteString("\nRecent pull requests:\n")
		for _, pr := range prs {
			b.WriteString(fmt.Sprintf("- [%s] %s | %s | %s\n", pr.Source, pr.Title, pr.Status, pr.URL))
		}
	}
	witems, err := h.repo.GetAllWorkItems(12, 0)
	if err == nil && len(witems) > 0 {
		b.WriteString("\nRecent work items (e.g. Jira):\n")
		for _, wi := range witems {
			b.WriteString(fmt.Sprintf("- [%s] %s | %s | %s\n", wi.Source, wi.Title, wi.Status, wi.URL))
		}
	}
	issues, err := h.repo.GetAllIssues(8, 0)
	if err == nil && len(issues) > 0 {
		b.WriteString("\nRecent issues:\n")
		for _, is := range issues {
			b.WriteString(fmt.Sprintf("- [%s] %s | %s\n", is.Source, is.Title, is.Status))
		}
	}
	if b.Len() == 0 {
		return "(no local entity context yet; run integration sync to populate data)"
	}
	return b.String()
}

func replaceWorkflowPlaceholders(tpl string, wf *database.AgentWorkflow, contextBlock, catalog string) string {
	s := tpl
	s = strings.ReplaceAll(s, "{{context}}", contextBlock)
	s = strings.ReplaceAll(s, "{{catalog}}", catalog)
	s = strings.ReplaceAll(s, "{{workflow_name}}", wf.Name)
	s = strings.ReplaceAll(s, "{{workflow_description}}", wf.Description)
	return s
}

func defaultWorkflowSystemPrompt() string {
	return `You are Caravela's workflow agent. You MUST respond with a single JSON object only (no markdown), of the form:
{"reasoning":"short plan","actions":[{"service_id":<number>,"action_id":"<string>","params":{}}]}
Rules:
- Use only service_id and action_id pairs that appear in the user message catalog.
- params must satisfy the action (strings, numbers, booleans as needed).
- If nothing should be done, use "actions":[].
- Prefer minimal, safe actions; one or two steps unless the user template requires more.`
}

func parseWorkflowAIPlan(raw string) (*workflowAIPlan, error) {
	raw = strings.TrimSpace(raw)
	var plan workflowAIPlan
	if err := json.Unmarshal([]byte(raw), &plan); err != nil {
		extracted := extractJSONObject(raw)
		if extracted == "" {
			return nil, fmt.Errorf("model output is not valid JSON: %w", err)
		}
		if err := json.Unmarshal([]byte(extracted), &plan); err != nil {
			return nil, fmt.Errorf("parse workflow plan: %w", err)
		}
	}
	if plan.Actions == nil {
		plan.Actions = []workflowAIAction{}
	}
	return &plan, nil
}

func extractJSONObject(s string) string {
	start := strings.Index(s, "{")
	if start < 0 {
		return ""
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return ""
}

// StartWorkflowScheduler runs interval-based workflows on a ticker.
func (h *Handler) StartWorkflowScheduler(ctx context.Context) {
	ticker := time.NewTicker(45 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				h.runDueIntervalWorkflows()
			}
		}
	}()
}

func (h *Handler) runDueIntervalWorkflows() {
	list, err := h.store.ListAgentWorkflowsForScheduling()
	if err != nil {
		log.Printf("workflows: list interval: %v", err)
		return
	}
	now := time.Now()
	for i := range list {
		wf := &list[i]
		d, err := time.ParseDuration(wf.RunInterval)
		if err != nil {
			log.Printf("workflow %d: bad run_interval %q: %v", wf.ID, wf.RunInterval, err)
			continue
		}
		if wf.LastRunAt != nil && now.Sub(*wf.LastRunAt) < d {
			continue
		}
		wfCopy := list[i]
		go func(w database.AgentWorkflow) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			if _, err := h.executeAgentWorkflow(ctx, &w, "interval"); err != nil {
				log.Printf("workflow %d interval run: %v", w.ID, err)
			}
		}(wfCopy)
	}
}

// OnFetchSuccessTriggerWorkflows runs after_fetch workflows for the service that just synced.
func (h *Handler) OnFetchSuccessTriggerWorkflows(_ context.Context, result scheduler.FetchResult) {
	list, err := h.store.ListAgentWorkflowsAfterFetchForService(result.ServiceID)
	if err != nil {
		log.Printf("workflows: after_fetch list: %v", err)
		return
	}
	now := time.Now()
	for i := range list {
		wf := list[i]
		if !wf.Enabled {
			continue
		}
		if wf.LastRunAt != nil {
			if d, err := time.ParseDuration(wf.RunInterval); err == nil && now.Sub(*wf.LastRunAt) < d {
				continue
			}
		}
		go func(w database.AgentWorkflow) {
			runCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			if _, err := h.executeAgentWorkflow(runCtx, &w, "after_fetch"); err != nil {
				log.Printf("workflow %d after_fetch: %v", w.ID, err)
			}
		}(wf)
	}
}
