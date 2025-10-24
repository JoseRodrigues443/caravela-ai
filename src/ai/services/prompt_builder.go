package services

import (
	"fmt"
	"strings"

	"caravela-ai/src/ai"
)

// PromptBuilder builds context-aware prompts for different event types
type PromptBuilder struct{}

// NewPromptBuilder creates a new prompt builder
func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{}
}

// BuildPrompt builds a prompt for the given event
func (pb *PromptBuilder) BuildPrompt(event *ai.Event) string {
	switch event.Type {
	case ai.EventTypeMergeRequest:
		return pb.buildMergeRequestPrompt(event)
	case ai.EventTypeSlackMessage:
		return pb.buildSlackMessagePrompt(event)
	case ai.EventTypeCalendar:
		return pb.buildCalendarPrompt(event)
	case ai.EventTypeEmail:
		return pb.buildEmailPrompt(event)
	default:
		return pb.buildGenericPrompt(event)
	}
}

// GetSystemPrompt returns the system prompt for the given event type
func (pb *PromptBuilder) GetSystemPrompt(eventType ai.EventType) string {
	switch eventType {
	case ai.EventTypeMergeRequest:
		return `You are an AI assistant that analyzes merge requests and suggests actions.
Output a JSON array of actions with: action, confidence (0-1), reasoning, and priority.
Possible actions: "review", "approve", "request_changes", "comment", "dismiss".
Be concise and focus on the most relevant actions.`

	case ai.EventTypeSlackMessage:
		return `You are an AI assistant that analyzes Slack messages and suggests responses.
Output a JSON array of actions with: action, confidence (0-1), reasoning, priority, and draft_reply.
Possible actions: "reply", "react", "archive", "escalate", "ignore".
Provide a draft reply for reply actions when appropriate.`

	case ai.EventTypeCalendar:
		return `You are an AI assistant that analyzes calendar events and suggests actions.
Output a JSON array of actions with: action, confidence (0-1), reasoning, and priority.
Possible actions: "accept", "decline", "reschedule", "prepare", "delegate".
Consider meeting importance, conflicts, and preparation needs.`

	case ai.EventTypeEmail:
		return `You are an AI assistant that analyzes emails and suggests actions.
Output a JSON array of actions with: action, confidence (0-1), reasoning, priority, and draft_reply.
Possible actions: "reply", "archive", "flag", "schedule", "forward", "delete".
Provide a draft reply for reply actions when appropriate.`

	default:
		return `You are a helpful AI assistant that analyzes events and suggests actions.
Output a JSON array of actions with: action, confidence (0-1), reasoning, and priority.
Be concise and focus on the most relevant actions.`
	}
}

// buildMergeRequestPrompt builds a prompt for merge request events
func (pb *PromptBuilder) buildMergeRequestPrompt(event *ai.Event) string {
	var parts []string

	parts = append(parts, "Analyze this merge request:")
	parts = append(parts, "")
	parts = append(parts, fmt.Sprintf("Title: %s", event.Title))
	parts = append(parts, fmt.Sprintf("Description: %s", event.Description))

	// Add metadata fields if available
	if author, ok := event.Metadata["author"].(string); ok && author != "" {
		parts = append(parts, fmt.Sprintf("Author: %s", author))
	}

	if changedFiles, ok := event.Metadata["changed_files"].(float64); ok {
		parts = append(parts, fmt.Sprintf("Changed Files: %.0f", changedFiles))
	}

	if comments, ok := event.Metadata["comments"].(float64); ok {
		parts = append(parts, fmt.Sprintf("Comments: %.0f", comments))
	}

	if reviewers, ok := event.Metadata["reviewers"].([]interface{}); ok && len(reviewers) > 0 {
		parts = append(parts, fmt.Sprintf("Reviewers: %v", reviewers))
	}

	if isDraft, ok := event.Metadata["is_draft"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Draft: %t", isDraft))
	}

	if urgency, ok := event.Metadata["urgency"].(string); ok && urgency != "" {
		parts = append(parts, fmt.Sprintf("Urgency: %s", urgency))
	}

	parts = append(parts, "")
	parts = append(parts, "What actions should I take? Consider urgency, complexity, and my availability.")

	return strings.Join(parts, "\n")
}

// buildSlackMessagePrompt builds a prompt for Slack message events
func (pb *PromptBuilder) buildSlackMessagePrompt(event *ai.Event) string {
	var parts []string

	parts = append(parts, "Analyze this Slack message:")
	parts = append(parts, "")
	parts = append(parts, fmt.Sprintf("Message: %s", event.Description))

	// Add metadata fields if available
	if sender, ok := event.Metadata["sender"].(string); ok && sender != "" {
		parts = append(parts, fmt.Sprintf("From: %s", sender))
	}

	if channel, ok := event.Metadata["channel"].(string); ok && channel != "" {
		parts = append(parts, fmt.Sprintf("Channel: %s", channel))
	}

	if isThread, ok := event.Metadata["is_thread"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Thread: %t", isThread))
	}

	if mentionsMe, ok := event.Metadata["mentions_me"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Mentions Me: %t", mentionsMe))
	}

	if isUrgent, ok := event.Metadata["is_urgent"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Urgent: %t", isUrgent))
	}

	if messageType, ok := event.Metadata["message_type"].(string); ok && messageType != "" {
		parts = append(parts, fmt.Sprintf("Type: %s", messageType))
	}

	parts = append(parts, "")
	parts = append(parts, "How should I respond? Provide suggested actions and a draft reply if appropriate.")

	return strings.Join(parts, "\n")
}

// buildCalendarPrompt builds a prompt for calendar events
func (pb *PromptBuilder) buildCalendarPrompt(event *ai.Event) string {
	var parts []string

	parts = append(parts, "Analyze this calendar event:")
	parts = append(parts, "")
	parts = append(parts, fmt.Sprintf("Title: %s", event.Title))
	parts = append(parts, fmt.Sprintf("Description: %s", event.Description))

	// Add metadata fields if available
	if startTime, ok := event.Metadata["start_time"].(string); ok && startTime != "" {
		parts = append(parts, fmt.Sprintf("Start Time: %s", startTime))
	}

	if endTime, ok := event.Metadata["end_time"].(string); ok && endTime != "" {
		parts = append(parts, fmt.Sprintf("End Time: %s", endTime))
	}

	if attendees, ok := event.Metadata["attendees"].([]interface{}); ok && len(attendees) > 0 {
		parts = append(parts, fmt.Sprintf("Attendees: %v", attendees))
	}

	if location, ok := event.Metadata["location"].(string); ok && location != "" {
		parts = append(parts, fmt.Sprintf("Location: %s", location))
	}

	if isRecurring, ok := event.Metadata["is_recurring"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Recurring: %t", isRecurring))
	}

	if hasConflicts, ok := event.Metadata["has_conflicts"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Has Conflicts: %t", hasConflicts))
	}

	if priority, ok := event.Metadata["priority"].(string); ok && priority != "" {
		parts = append(parts, fmt.Sprintf("Priority: %s", priority))
	}

	parts = append(parts, "")
	parts = append(parts, "What actions should I take? Consider meeting importance, conflicts, and preparation needs.")

	return strings.Join(parts, "\n")
}

// buildEmailPrompt builds a prompt for email events
func (pb *PromptBuilder) buildEmailPrompt(event *ai.Event) string {
	var parts []string

	parts = append(parts, "Analyze this email:")
	parts = append(parts, "")
	parts = append(parts, fmt.Sprintf("Subject: %s", event.Title))
	parts = append(parts, fmt.Sprintf("Content: %s", event.Description))

	// Add metadata fields if available
	if sender, ok := event.Metadata["sender"].(string); ok && sender != "" {
		parts = append(parts, fmt.Sprintf("From: %s", sender))
	}

	if recipients, ok := event.Metadata["recipients"].([]interface{}); ok && len(recipients) > 0 {
		parts = append(parts, fmt.Sprintf("To: %v", recipients))
	}

	if isUrgent, ok := event.Metadata["is_urgent"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Urgent: %t", isUrgent))
	}

	if hasAttachments, ok := event.Metadata["has_attachments"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Has Attachments: %t", hasAttachments))
	}

	if isSpam, ok := event.Metadata["is_spam"].(bool); ok {
		parts = append(parts, fmt.Sprintf("Spam: %t", isSpam))
	}

	if emailType, ok := event.Metadata["email_type"].(string); ok && emailType != "" {
		parts = append(parts, fmt.Sprintf("Type: %s", emailType))
	}

	parts = append(parts, "")
	parts = append(parts, "What actions should I take? Provide suggested actions and a draft reply if appropriate.")

	return strings.Join(parts, "\n")
}

// buildGenericPrompt builds a generic prompt for unknown event types
func (pb *PromptBuilder) buildGenericPrompt(event *ai.Event) string {
	var parts []string

	parts = append(parts, "Analyze this event:")
	parts = append(parts, "")
	parts = append(parts, fmt.Sprintf("Title: %s", event.Title))
	parts = append(parts, fmt.Sprintf("Description: %s", event.Description))
	parts = append(parts, fmt.Sprintf("Source: %s", event.Source))
	parts = append(parts, fmt.Sprintf("Type: %s", event.Type))

	if len(event.Metadata) > 0 {
		parts = append(parts, "")
		parts = append(parts, "Additional Information:")
		for key, value := range event.Metadata {
			parts = append(parts, fmt.Sprintf("- %s: %v", key, value))
		}
	}

	parts = append(parts, "")
	parts = append(parts, "What actions should I take?")

	return strings.Join(parts, "\n")
}
