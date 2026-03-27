package integrations

import (
	"caravela-ai/src/ai"
	"caravela-ai/src/ai/providers"
	"caravela-ai/src/integrations"
	"context"
	"errors"
	"fmt"
)

// AIIntegration implements the Integration interface for AI actions
// This integration does not fetch data, but provides actions for custom AI prompts
type AIIntegration struct {
	Name        string
	aiRouter    *ai.AIRouter
	initialized bool
	dryRun      bool
	config      map[string]interface{}
}

// GetName returns the name of the AI integration
func (a *AIIntegration) GetName() string {
	return a.Name
}

// Initialize sets up the AI integration
func (a *AIIntegration) Initialize(config map[string]interface{}) error {
	a.config = config

	// Create AI configuration
	aiConfig := &ai.Config{
		Mode:        ai.ModeLocal,
		PrivacyMode: true,
		LocalModel:  "llama3.2:3b",
	}

	// Allow configuration overrides
	if mode, ok := config["mode"].(string); ok && mode != "" {
		aiConfig.Mode = ai.ProviderMode(mode)
	}
	if model, ok := config["model"].(string); ok && model != "" {
		aiConfig.LocalModel = model
	}

	// Create AI router
	a.aiRouter = ai.NewAIRouter(aiConfig)

	// Create providers
	ollamaProvider := providers.NewOllamaProvider("", "")
	cloudProvider := providers.NewCloudProvider(ollamaProvider, "", "")

	// Set providers in router
	a.aiRouter.SetProviders(ollamaProvider, cloudProvider, nil)

	a.initialized = true
	return nil
}

// Validate checks if the AI integration is properly configured
func (a *AIIntegration) Validate() error {
	if !a.initialized {
		return errors.New("AI integration not initialized")
	}
	if a.aiRouter == nil {
		return errors.New("AI router not configured")
	}
	return nil
}

// GetType returns the type of the integration
func (a *AIIntegration) GetType() string {
	return "ai"
}

// SetDryRun sets dry run mode
func (a *AIIntegration) SetDryRun(dryRun bool) {
	a.dryRun = dryRun
}

// GetSchema returns the configuration schema for AI integration
func (a *AIIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "ai",
		Name:        "AI",
		Description: "AI integration for custom prompts and AI-powered actions",
		Category:    integrations.IntegrationCategoryAI,
		Icon:        "sparkles",
		Fields: []integrations.IntegrationField{
			{
				Name:        "model",
				Label:       "Model",
				Type:        "text",
				Required:    false,
				Description: "AI model to use (default: llama3.2:3b)",
				Placeholder: "llama3.2:3b",
			},
			{
				Name:        "mode",
				Label:       "Mode",
				Type:        "select",
				Required:    false,
				Description: "AI mode (local, cloud, auto)",
				Options: []integrations.FieldOption{
					{Value: "local", Label: "Local"},
					{Value: "cloud", Label: "Cloud"},
					{Value: "auto", Label: "Auto"},
				},
			},
		},
		Credentials: []integrations.IntegrationCredential{},
		Actions:     a.GetActions(),
	}
}

// GetDefaultSettings returns default settings
func (a *AIIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "0", // AI integration doesn't fetch data
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for settings
func (a *AIIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "0", // No fetching
		FetchIntervalOptions: []integrations.FetchIntervalOption{},
		CustomFields:         []integrations.IntegrationSettingsField{},
	}
}

// ValidateSettings validates settings
func (a *AIIntegration) ValidateSettings(settings map[string]interface{}) error {
	// No validation needed for AI integration
	return nil
}

// GetActions returns the list of actions supported by AI integration
func (a *AIIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "custom_prompt",
			Name:        "Custom AI Prompt",
			Description: "Execute a custom AI prompt with entity context",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericIssue", "GenericPullRequest", "GenericWorkItem"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "prompt",
					Label:       "Prompt",
					Type:        "textarea",
					Required:    true,
					Description: "Custom AI prompt. Use {{entity}} to reference the entity data.",
				},
				{
					Name:        "system_prompt",
					Label:       "System Prompt",
					Type:        "textarea",
					Required:    false,
					Description: "Optional system prompt to guide AI behavior",
				},
				{
					Name:        "temperature",
					Label:       "Temperature",
					Type:        "number",
					Required:    false,
					Description: "Temperature for AI response (0.0-2.0, default: 0.7)",
					Default:     0.7,
				},
				{
					Name:        "max_tokens",
					Label:       "Max Tokens",
					Type:        "number",
					Required:    false,
					Description: "Maximum tokens in response (default: 500)",
					Default:     500,
				},
			},
		},
		{
			ID:          "summarize",
			Name:        "Summarize",
			Description: "Generate a summary of the entity",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericIssue", "GenericPullRequest"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "style",
					Label:       "Summary Style",
					Type:        "select",
					Required:    false,
					Description: "Style of summary",
					Default:     "brief",
					Options: []integrations.FieldOption{
						{Value: "brief", Label: "Brief"},
						{Value: "detailed", Label: "Detailed"},
						{Value: "bullet", Label: "Bullet Points"},
					},
				},
			},
		},
		{
			ID:          "suggest_action",
			Name:        "Suggest Action",
			Description: "Get AI suggestions for actions based on the entity",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericIssue", "GenericPullRequest"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "context",
					Label:       "Additional Context",
					Type:        "textarea",
					Required:    false,
					Description: "Additional context for action suggestions",
				},
			},
		},
	}
}

// ExecuteAction executes an AI action
func (a *AIIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := a.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Integration not validated: %v", err),
		}, nil
	}

	if a.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute AI action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	switch actionID {
	case "custom_prompt":
		return a.executeCustomPrompt(ctx, params)
	case "summarize":
		return a.executeSummarize(ctx, params)
	case "suggest_action":
		return a.executeSuggestAction(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", actionID),
		}, nil
	}
}

// executeCustomPrompt executes a custom AI prompt
func (a *AIIntegration) executeCustomPrompt(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	prompt, _ := params["prompt"].(string)
	systemPrompt, _ := params["system_prompt"].(string)
	temperature := 0.7
	maxTokens := 500

	if prompt == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "prompt is required",
		}, nil
	}

	if temp, ok := params["temperature"].(float64); ok {
		temperature = temp
	}
	if max, ok := params["max_tokens"].(float64); ok {
		maxTokens = int(max)
	}

	// If entity data is provided, format it into the prompt
	if entity, ok := params["entity"].(map[string]interface{}); ok {
		// Replace {{entity}} placeholder with formatted entity data
		entityJSON := fmt.Sprintf("%+v", entity)
		prompt = fmt.Sprintf("%s\n\nEntity Data: %s", prompt, entityJSON)
	}

	messages := []ai.Message{}
	if systemPrompt != "" {
		messages = append(messages, ai.Message{Role: "system", Content: systemPrompt})
	}
	messages = append(messages, ai.Message{Role: "user", Content: prompt})

	model := "llama3.2:3b"
	if config := a.aiRouter.GetConfig(); config != nil {
		model = config.LocalModel
	}

	req := &ai.CompletionRequest{
		Model:       model,
		Messages:    messages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	resp, err := a.aiRouter.Complete(ctx, req)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("AI completion failed: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "AI prompt executed successfully",
		Data: map[string]interface{}{
			"response":   resp.Content,
			"usage":      resp.Usage,
			"model":      resp.Model,
			"latency_ms": resp.Latency.Milliseconds(),
		},
	}, nil
}

// executeSummarize generates a summary
func (a *AIIntegration) executeSummarize(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	style, _ := params["style"].(string)
	if style == "" {
		style = "brief"
	}

	systemPrompt := "You are a helpful assistant that creates summaries."
	userPrompt := fmt.Sprintf("Please create a %s summary of the following entity:", style)

	if entity, ok := params["entity"].(map[string]interface{}); ok {
		entityJSON := fmt.Sprintf("%+v", entity)
		userPrompt = fmt.Sprintf("%s\n\n%s", userPrompt, entityJSON)
	} else {
		return &integrations.ActionResult{
			Success: false,
			Error:   "entity data is required for summarization",
		}, nil
	}

	model := "llama3.2:3b"
	if config := a.aiRouter.GetConfig(); config != nil {
		model = config.LocalModel
	}

	req := &ai.CompletionRequest{
		Model:       model,
		Messages:    []ai.Message{{Role: "system", Content: systemPrompt}, {Role: "user", Content: userPrompt}},
		Temperature: 0.3,
		MaxTokens:   200,
	}

	resp, err := a.aiRouter.Complete(ctx, req)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("AI summarization failed: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Summary generated successfully",
		Data: map[string]interface{}{
			"summary":    resp.Content,
			"style":      style,
			"usage":      resp.Usage,
			"latency_ms": resp.Latency.Milliseconds(),
		},
	}, nil
}

// executeSuggestAction generates action suggestions
func (a *AIIntegration) executeSuggestAction(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	contextStr, _ := params["context"].(string)

	systemPrompt := "You are a helpful assistant that suggests relevant actions based on entity data. Return a JSON array of action suggestions with 'action', 'description', and 'reason' fields."
	userPrompt := "Based on this entity data, suggest relevant actions:"

	if entity, ok := params["entity"].(map[string]interface{}); ok {
		entityJSON := fmt.Sprintf("%+v", entity)
		userPrompt = fmt.Sprintf("%s\n\n%s", userPrompt, entityJSON)
		if contextStr != "" {
			userPrompt = fmt.Sprintf("%s\n\nAdditional Context: %s", userPrompt, contextStr)
		}
	} else {
		return &integrations.ActionResult{
			Success: false,
			Error:   "entity data is required for action suggestions",
		}, nil
	}

	model := "llama3.2:3b"
	if config := a.aiRouter.GetConfig(); config != nil {
		model = config.LocalModel
	}

	req := &ai.CompletionRequest{
		Model:       model,
		Messages:    []ai.Message{{Role: "system", Content: systemPrompt}, {Role: "user", Content: userPrompt}},
		Temperature: 0.5,
		MaxTokens:   300,
		Format:      "json",
	}

	resp, err := a.aiRouter.Complete(ctx, req)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("AI action suggestion failed: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Action suggestions generated successfully",
		Data: map[string]interface{}{
			"suggestions": resp.Content,
			"usage":       resp.Usage,
			"latency_ms":  resp.Latency.Milliseconds(),
		},
	}, nil
}

// Data collection methods - all return empty since AI integration doesn't fetch data
func (a *AIIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	return []integrations.GenericUser{}, nil
}

func (a *AIIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	return []integrations.GenericIssue{}, nil
}

func (a *AIIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	return []integrations.GenericPullRequest{}, nil
}

func (a *AIIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	return []integrations.GenericWorkItem{}, nil
}

func (a *AIIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	return []integrations.GenericNotification{}, nil
}

func (a *AIIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	return []integrations.GenericMessage{}, nil
}

func (a *AIIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	return []integrations.GenericChannel{}, nil
}

func init() {
	// Register this integration with the registry
	integrations.RegisterIntegration("ai", &AIIntegration{})
}
