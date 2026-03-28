package cursorapp

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"caravela-ai/src/integrations"
)

// CursorIntegration launches Cursor on this machine: open a folder and optionally start Agent or Chat with a prompt.
type CursorIntegration struct {
	Name         string
	CursorBinary string
	initialized  bool
	dryRun       bool
}

func (c *CursorIntegration) GetName() string {
	if c.Name != "" {
		return c.Name
	}
	return "Cursor"
}

func (c *CursorIntegration) Initialize(config map[string]interface{}) error {
	if name, ok := config["name"].(string); ok {
		c.Name = name
	}
	c.CursorBinary = "cursor"
	if b, ok := config["cursor_binary"].(string); ok && strings.TrimSpace(b) != "" {
		c.CursorBinary = strings.TrimSpace(b)
	}
	c.initialized = true
	return nil
}

func (c *CursorIntegration) Validate() error {
	if !c.initialized {
		return errors.New("integration not initialized")
	}
	return nil
}

func (c *CursorIntegration) GetType() string {
	return "cursor"
}

func (c *CursorIntegration) SetDryRun(dryRun bool) {
	c.dryRun = dryRun
}

func (c *CursorIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "cursor",
		Name:        "Cursor",
		Description: "Open Cursor on a folder; start Agent (terminal) or Editor / Chat with an optional prompt",
		Category:    integrations.IntegrationCategoryDevelopment,
		Icon:        "cursor",
		Fields: []integrations.IntegrationField{
			{
				Name:        "cursor_binary",
				Label:       "Cursor CLI path",
				Type:        "text",
				Required:    false,
				Description: "Executable name or path (default: cursor). Must be on PATH or an absolute path to the Cursor CLI.",
				Placeholder: "cursor",
			},
		},
		Credentials: []integrations.IntegrationCredential{},
		Actions:     c.GetActions(),
	}
}

func (c *CursorIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "0",
		Enabled:        true,
		CustomSettings: map[string]interface{}{},
	}
}

func (c *CursorIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "0",
		FetchIntervalOptions: []integrations.FetchIntervalOption{},
		CustomFields:         []integrations.IntegrationSettingsField{},
	}
}

func (c *CursorIntegration) ValidateSettings(map[string]interface{}) error {
	return nil
}

func (c *CursorIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	return []integrations.GenericUser{}, nil
}

func (c *CursorIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	return []integrations.GenericIssue{}, nil
}

func (c *CursorIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	return []integrations.GenericPullRequest{}, nil
}

func (c *CursorIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	return []integrations.GenericWorkItem{}, nil
}

func (c *CursorIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	return []integrations.GenericNotification{}, nil
}

func (c *CursorIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	return []integrations.GenericMessage{}, nil
}

func (c *CursorIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	return []integrations.GenericChannel{}, nil
}

func (c *CursorIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "open_workspace",
			Name:        "Open workspace",
			Description: "Open a folder in Cursor; optionally launch Agent with a prompt or open Chat / Editor only",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericWorkItem", "GenericIssue"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "folder",
					Label:       "Folder path",
					Type:        "text",
					Required:    true,
					Description: "Absolute path or ~ for home. Example: ~/code/my-app",
					Placeholder: "~",
				},
				{
					Name:        "mode",
					Label:       "Mode",
					Type:        "select",
					Required:    true,
					Description: "Agent opens the Cursor Agent in the terminal for this workspace. Editor opens the IDE. Chat opens the standalone chat window.",
					Default:     "agent",
					Options: []integrations.FieldOption{
						{Value: "agent", Label: "Agent (terminal)"},
						{Value: "editor", Label: "Editor only"},
						{Value: "chat", Label: "Chat window"},
					},
				},
				{
					Name:        "prompt",
					Label:       "Initial prompt",
					Type:        "textarea",
					Required:    false,
					Description: "Used when mode is Agent: passed to `cursor agent` as the initial prompt. Ignored for Editor and Chat.",
					Placeholder: "Summarize the codebase and suggest refactors",
				},
				{
					Name:        "new_window",
					Label:       "New editor window",
					Type:        "boolean",
					Required:    false,
					Description: "When mode is Editor, pass -n to force a new window",
					Default:     true,
				},
			},
		},
	}
}

func (c *CursorIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := c.Validate(); err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	if actionID != "open_workspace" {
		return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("unknown action: %s", actionID)}, nil
	}

	folderRaw, _ := params["folder"].(string)
	folder, err := expandPath(strings.TrimSpace(folderRaw))
	if err != nil || folder == "" {
		return &integrations.ActionResult{Success: false, Error: "folder is required"}, nil
	}
	if st, err := os.Stat(folder); err != nil || !st.IsDir() {
		return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("folder not found or not a directory: %s", folder)}, nil
	}

	mode, _ := params["mode"].(string)
	if mode == "" {
		mode = "agent"
	}
	prompt := strings.TrimSpace(toString(params["prompt"]))
	newWin := parseBoolParam(params["new_window"], true)

	if c.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would open Cursor mode=%s folder=%s", mode, folder),
			Data: map[string]interface{}{
				"mode": mode, "folder": folder, "prompt": prompt, "new_window": newWin,
			},
		}, nil
	}

	bin := c.CursorBinary
	if bin == "" {
		bin = "cursor"
	}

	switch mode {
	case "editor":
		args := []string{}
		if newWin {
			args = append(args, "-n")
		}
		args = append(args, folder)
		if err := c.startDetached(bin, args...); err != nil {
			return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
		}
	case "chat":
		args := []string{"--chat", folder}
		if err := c.startDetached(bin, args...); err != nil {
			return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
		}
	case "agent":
		args := []string{"agent", "--workspace", folder}
		if prompt != "" {
			args = append(args, prompt)
		}
		if err := c.startDetached(bin, args...); err != nil {
			return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
		}
	default:
		return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("invalid mode: %s", mode)}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Cursor launch requested",
		Data: map[string]interface{}{
			"mode": mode, "folder": folder, "prompt": prompt,
		},
	}, nil
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func expandPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("empty path")
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			return home, nil
		}
		return filepath.Join(home, path[2:]), nil
	}
	return filepath.Abs(path)
}

func parseBoolParam(v interface{}, def bool) bool {
	if v == nil {
		return def
	}
	switch b := v.(type) {
	case bool:
		return b
	case float64:
		return b != 0
	case string:
		s := strings.TrimSpace(strings.ToLower(b))
		if s == "true" || s == "1" || s == "yes" {
			return true
		}
		if s == "false" || s == "0" || s == "no" {
			return false
		}
		return def
	default:
		return def
	}
}

func (c *CursorIntegration) startDetached(bin string, args ...string) error {
	path := bin
	if !filepath.IsAbs(bin) && !strings.Contains(bin, string(os.PathSeparator)) {
		if lp, err := exec.LookPath(bin); err == nil {
			path = lp
		}
	}
	// Avoid request-scoped context so the child is not killed when the HTTP handler returns.
	cmd := exec.Command(path, args...)
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", path, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func init() {
	integrations.RegisterIntegration("cursor", &CursorIntegration{})
}
