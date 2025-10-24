package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"caravela-ai/src/ai"
)

// EventProcessor processes events and generates AI-powered action suggestions
type EventProcessor struct {
	aiRouter      *ai.AIRouter
	promptBuilder *PromptBuilder
}

// NewEventProcessor creates a new event processor
func NewEventProcessor(aiRouter *ai.AIRouter) *EventProcessor {
	return &EventProcessor{
		aiRouter:      aiRouter,
		promptBuilder: NewPromptBuilder(),
	}
}

// SuggestActions analyzes an event and returns AI-generated action suggestions
func (ep *EventProcessor) SuggestActions(ctx context.Context, event *ai.Event) ([]ai.ActionSuggestion, error) {
	// 1. Build context-aware prompt
	prompt := ep.promptBuilder.BuildPrompt(event)

	// 2. Request structured JSON output
	req := &ai.CompletionRequest{
		Model: ep.aiRouter.GetConfig().LocalModel,
		Messages: []ai.Message{
			{Role: "system", Content: ep.promptBuilder.GetSystemPrompt(event.Type)},
			{Role: "user", Content: prompt},
		},
		Temperature: 0.3, // Low for consistent outputs
		MaxTokens:   300, // Enough for multiple suggestions
		Format:      "json",
	}

	// 3. Get AI response
	resp, err := ep.aiRouter.Complete(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI response: %w", err)
	}

	// 4. Parse structured response
	var suggestions []ai.ActionSuggestion
	if err := json.Unmarshal([]byte(resp.Content), &suggestions); err != nil {
		// If JSON parsing fails, try to extract JSON from the response
		jsonStr := extractJSONFromResponse(resp.Content)
		if jsonStr != "" {
			if err := json.Unmarshal([]byte(jsonStr), &suggestions); err != nil {
				return nil, fmt.Errorf("failed to parse AI response as JSON: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to parse AI response as JSON: %w", err)
		}
	}

	// 5. Validate and clean suggestions
	suggestions = ep.validateSuggestions(suggestions, event.Type)

	return suggestions, nil
}

// ProcessEvent processes an event and returns suggestions with metadata
func (ep *EventProcessor) ProcessEvent(ctx context.Context, event *ai.Event) (*EventProcessingResult, error) {
	start := time.Now()

	suggestions, err := ep.SuggestActions(ctx, event)
	if err != nil {
		return nil, fmt.Errorf("failed to suggest actions: %w", err)
	}

	latency := time.Since(start)

	return &EventProcessingResult{
		Event:       event,
		Suggestions: suggestions,
		Latency:     latency,
		ProcessedAt: time.Now(),
	}, nil
}

// BatchProcessEvents processes multiple events in parallel
func (ep *EventProcessor) BatchProcessEvents(ctx context.Context, events []*ai.Event) ([]*EventProcessingResult, error) {
	results := make([]*EventProcessingResult, len(events))
	errors := make([]error, len(events))

	// Process events in parallel (limit concurrency to avoid overwhelming the AI provider)
	semaphore := make(chan struct{}, 5) // Max 5 concurrent requests
	done := make(chan struct{}, len(events))

	for i, event := range events {
		go func(index int, evt *ai.Event) {
			semaphore <- struct{}{}        // Acquire
			defer func() { <-semaphore }() // Release

			result, err := ep.ProcessEvent(ctx, evt)
			results[index] = result
			errors[index] = err
			done <- struct{}{} // Signal completion
		}(i, event)
	}

	// Wait for all goroutines to complete
	for i := 0; i < len(events); i++ {
		<-done
	}

	// Check for errors
	var hasErrors bool
	for _, err := range errors {
		if err != nil {
			hasErrors = true
			break
		}
	}

	if hasErrors {
		return results, fmt.Errorf("some events failed to process")
	}

	return results, nil
}

// validateSuggestions validates and cleans action suggestions
func (ep *EventProcessor) validateSuggestions(suggestions []ai.ActionSuggestion, eventType ai.EventType) []ai.ActionSuggestion {
	var validSuggestions []ai.ActionSuggestion

	for _, suggestion := range suggestions {
		// Validate confidence score
		if suggestion.Confidence < 0.0 || suggestion.Confidence > 1.0 {
			suggestion.Confidence = 0.5 // Default to medium confidence
		}

		// Validate priority
		if suggestion.Priority != "high" && suggestion.Priority != "medium" && suggestion.Priority != "low" {
			suggestion.Priority = "medium" // Default to medium priority
		}

		// Validate action based on event type
		if ep.isValidAction(suggestion.Action, eventType) {
			validSuggestions = append(validSuggestions, suggestion)
		}
	}

	// Sort by confidence (highest first)
	for i := 0; i < len(validSuggestions)-1; i++ {
		for j := i + 1; j < len(validSuggestions); j++ {
			if validSuggestions[i].Confidence < validSuggestions[j].Confidence {
				validSuggestions[i], validSuggestions[j] = validSuggestions[j], validSuggestions[i]
			}
		}
	}

	// Limit to top 5 suggestions
	if len(validSuggestions) > 5 {
		validSuggestions = validSuggestions[:5]
	}

	return validSuggestions
}

// isValidAction checks if an action is valid for the given event type
func (ep *EventProcessor) isValidAction(action string, eventType ai.EventType) bool {
	switch eventType {
	case ai.EventTypeMergeRequest:
		validActions := []string{"review", "approve", "request_changes", "comment", "dismiss"}
		for _, validAction := range validActions {
			if action == validAction {
				return true
			}
		}
	case ai.EventTypeSlackMessage:
		validActions := []string{"reply", "react", "archive", "escalate", "ignore"}
		for _, validAction := range validActions {
			if action == validAction {
				return true
			}
		}
	case ai.EventTypeCalendar:
		validActions := []string{"accept", "decline", "reschedule", "prepare", "delegate"}
		for _, validAction := range validActions {
			if action == validAction {
				return true
			}
		}
	case ai.EventTypeEmail:
		validActions := []string{"reply", "archive", "flag", "schedule", "forward", "delete"}
		for _, validAction := range validActions {
			if action == validAction {
				return true
			}
		}
	default:
		// For unknown event types, accept any action
		return true
	}

	return false
}

// EventProcessingResult represents the result of processing an event
type EventProcessingResult struct {
	Event       *ai.Event             `json:"event"`
	Suggestions []ai.ActionSuggestion `json:"suggestions"`
	Latency     time.Duration         `json:"latency"`
	ProcessedAt time.Time             `json:"processed_at"`
}

// extractJSONFromResponse attempts to extract JSON from a response that might contain extra text
func extractJSONFromResponse(response string) string {
	// Look for JSON array or object
	start := -1
	end := -1

	for i, char := range response {
		if char == '[' || char == '{' {
			if start == -1 {
				start = i
			}
		} else if char == ']' || char == '}' {
			end = i + 1
		}
	}

	if start != -1 && end != -1 && end > start {
		return response[start:end]
	}

	return ""
}
