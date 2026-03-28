package api

import "net/http"

// GetWorkflowLibrary handles GET /api/workflows/library (recipes + per-integration prompt examples).
func (h *Handler) GetWorkflowLibrary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"recipes":         workflowRecipes(),
		"prompt_examples": integrationPromptExamples(),
	})
}

// WorkflowRecipe is a pre-made template; service IDs are resolved in the UI by matching integration types.
type WorkflowRecipe struct {
	ID                    string `json:"id"`
	Title                 string `json:"title"`
	Description           string `json:"description"`
	Category              string `json:"category"`
	Trigger               string `json:"trigger"`
	RunInterval           string `json:"run_interval"`
	SourceIntegrationType string `json:"source_integration_type,omitempty"`
	TargetIntegrationType string `json:"target_integration_type,omitempty"`
	SystemPrompt          string `json:"system_prompt,omitempty"`
	UserPromptTemplate    string `json:"user_prompt_template"`
}

// IntegrationPromptExample is copy-paste text for system or user prompts, scoped by integration family.
type IntegrationPromptExample struct {
	ID                  string `json:"id"`
	IntegrationType     string `json:"integration_type"`
	Title               string `json:"title"`
	Hint                string `json:"hint"`
	SystemPromptSnippet string `json:"system_prompt_snippet,omitempty"`
	UserPromptSnippet   string `json:"user_prompt_snippet,omitempty"`
}

func workflowRecipes() []WorkflowRecipe {
	return []WorkflowRecipe{
		{
			ID:          "github-pr-to-jira-task",
			Title:       "GitHub PR → Jira task",
			Description: "After sync, plan creating or updating a Jira task from the newest open PRs (titles, branches, CI).",
			Category:    "Dev",
			Trigger:     workflowTriggerAfterFetch,
			RunInterval: "2h",
			SourceIntegrationType: "github",
			TargetIntegrationType: "jira",
			UserPromptTemplate: `You connect development work across tools.

{{context}}

{{catalog}}

When recent GitHub pull requests look like they need tracking in Jira, propose actions using only service_id and action_id from the catalog.
Prefer create_task or add_comment on Jira with titles/summaries derived from PR titles. If nothing is needed, return an empty actions array.`,
		},
		{
			ID:          "jira-to-slack-update",
			Title:       "Jira updates → Slack",
			Description: "Summarize recent work items and post a short update to Slack when appropriate.",
			Category:    "Comms",
			Trigger:     workflowTriggerInterval,
			RunInterval: "4h",
			SourceIntegrationType: "jira",
			TargetIntegrationType: "slack",
			UserPromptTemplate: `Summarize notable Jira work items from context for teammates.

{{context}}

{{catalog}}

If a concise Slack post would help (post_to_channel or send_message), propose one action with channel/message params from the catalog. Otherwise actions:[].`,
		},
		{
			ID:          "gitlab-mr-review-reminder",
			Title:       "GitLab MR → review reminder",
			Description: "Draft a short review checklist comment on open merge requests when useful.",
			Category:    "Dev",
			Trigger:     workflowTriggerManual,
			RunInterval: "1h",
			SourceIntegrationType: "gitlab",
			TargetIntegrationType: "gitlab",
			UserPromptTemplate: `From recent merge requests in context, pick at most one where a short review checklist comment would help.

{{context}}

{{catalog}}

Use comment_on_mr only with valid params from the catalog. If no MR needs a comment, return actions:[].`,
		},
		{
			ID:          "gmail-vip-to-slack",
			Title:       "Important mail → Slack ping",
			Description: "When context suggests urgent or VIP threads, propose posting to Slack (human can refine channels).",
			Category:    "Comms",
			Trigger:     workflowTriggerAfterFetch,
			RunInterval: "30m",
			SourceIntegrationType: "gmail",
			TargetIntegrationType: "slack",
			UserPromptTemplate: `You triage email context for urgency.

{{context}}

{{catalog}}

Only propose Slack actions if clearly justified; use exact action_ids. Empty actions if uncertain.`,
		},
		{
			ID:          "zapier-fan-out",
			Title:       "Event → Zapier webhook",
			Description: "Build a minimal JSON-friendly payload and trigger a Zap when context warrants automation.",
			Category:    "Automation",
			Trigger:     workflowTriggerManual,
			RunInterval: "1h",
			SourceIntegrationType: "zapier",
			TargetIntegrationType: "zapier",
			UserPromptTemplate: `From context, if an external automation should run, propose trigger_webhook with safe params.

{{context}}

{{catalog}}

Otherwise actions:[].`,
		},
		{
			ID:          "ai-summarize-then-act",
			Title:       "Summarize then suggest actions",
			Description: "Uses AI integration plus another service: summarize context, then one follow-up action if useful.",
			Category:    "AI",
			Trigger:     workflowTriggerManual,
			RunInterval: "1h",
			SourceIntegrationType: "ai",
			TargetIntegrationType: "",
			UserPromptTemplate: `First, treat summarize or custom_prompt on the AI service if present in the catalog for the latest context.
Then, if a second tool should act on that summary, add a second action.

{{context}}

{{catalog}}

Keep the plan minimal (0–2 actions).`,
		},
	}
}

func integrationPromptExamples() []IntegrationPromptExample {
	return []IntegrationPromptExample{
		{
			ID:              "gh-pr-triage",
			IntegrationType: "github",
			Title:           "Triage open PRs",
			Hint:            "Ask the model to label, request reviewers, or comment based on CI/metadata.",
			UserPromptSnippet: `From the recent pull requests in context, identify one that needs triage (labels, comment, or reviewers).
Propose only actions that exist in the catalog. Explain briefly in "reasoning".`,
		},
		{
			ID:              "gh-issue-close-duplicate",
			IntegrationType: "github",
			Title:           "Close as duplicate",
			Hint:            "When two issues clearly match.",
			UserPromptSnippet: `If context shows duplicate issues, propose update_issue_labels or comment_on_issue to mark duplicate and link the canonical issue. Empty actions if unclear.`,
		},
		{
			ID:              "gl-pipeline-followup",
			IntegrationType: "gitlab",
			Title:           "Failed pipeline follow-up",
			Hint:            "Comment or label when pipeline_state indicates failure.",
			UserPromptSnippet: `Focus on merge requests with failed or running pipelines. Propose a single comment_on_mr or label update if the catalog supports it.`,
		},
		{
			ID:              "jira-standup",
			IntegrationType: "jira",
			Title:           "Stand-up style comment",
			Hint:            "Transition + comment for daily standup.",
			UserPromptSnippet: `Pick one "In Progress" work item and propose add_comment with yesterday/today/blockers style text, or update_task_status if appropriate.`,
		},
		{
			ID:              "jira-release",
			IntegrationType: "jira",
			Title:           "Move done items for release",
			Hint:            "Batch-style reasoning (still one JSON plan).",
			UserPromptSnippet: `From work items, find candidates ready for "Done" or release; propose update_task_status with exact status names from context.`,
		},
		{
			ID:              "slack-incident",
			IntegrationType: "slack",
			Title:           "Incident channel post",
			Hint:            "post_to_channel with thread_ts if needed.",
			UserPromptSnippet: `Draft a short incident-style post_to_channel if notifications or context imply an incident; include channel id/name from catalog params. Otherwise actions:[].`,
		},
		{
			ID:              "slack-dm-digest",
			IntegrationType: "slack",
			Title:           "DM digest",
			Hint:            "send_message to user.",
			UserPromptSnippet: `Summarize top items from context into a brief send_message for one user; use catalog for required user/channel fields.`,
		},
		{
			ID:              "gmail-newsletter-archive",
			IntegrationType: "gmail",
			Title:           "Label & archive newsletters",
			Hint:            "Low-risk automation pattern.",
			UserPromptSnippet: `For newsletter-like threads in context, propose add_label and archive_email only when confident; otherwise [].`,
		},
		{
			ID:              "gmail-reply-template",
			IntegrationType: "gmail",
			Title:           "Canned reply",
			Hint:            "reply_to_email with fixed tone.",
			UserPromptSnippet: `Propose reply_to_email for one thread that needs a polite holding response; include minimal quoted context in params per catalog.`,
		},
		{
			ID:              "zapier-hook-minimal",
			IntegrationType: "zapier",
			Title:           "Minimal webhook payload",
			Hint:            "Ids and types only for Zap steps.",
			UserPromptSnippet: `Emit trigger_webhook with a small JSON-safe payload: entity ids, source, and event type. No secrets.`,
		},
		{
			ID:              "ai-json-only",
			IntegrationType: "ai",
			Title:           "Strict JSON planner",
			Hint:            "Tighten system side for noisy models.",
			SystemPromptSnippet: `Respond with JSON only: {"reasoning":"","actions":[{"service_id":0,"action_id":"","params":{}}]}.
Never include markdown. If unsure, "actions":[].`,
		},
		{
			ID:              "generic-escalation",
			IntegrationType: "generic",
			Title:           "Escalation pattern",
			Hint:            "Works with any catalog.",
			UserPromptSnippet: `Decide if human escalation is needed from context. If yes, propose exactly one notify-style action (e.g. Slack or email) with clear text; else [].`,
		},
	}
}
