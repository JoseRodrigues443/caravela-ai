package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"caravela-ai/src/integrations"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCPIntegration connects to any MCP server over stdio (subprocess) or streamable HTTP.
// It exposes protocol operations as integration actions and optional scheduled fetch of tool listings.
type MCPIntegration struct {
	Name             string
	initialized      bool
	dryRun           bool
	config           map[string]interface{}
	transport        string
	command          string
	args             []string
	url              string
	httpHeaders      map[string]string
	stdioEnv         map[string]string
	disableSSE       bool
	operationTimeout time.Duration
}

const (
	defaultClientName    = "caravela-mcp"
	defaultClientVersion = "1.0.0"
	defaultOpTimeout     = 60 * time.Second
)

// GetName implements integrations.Integration.
func (m *MCPIntegration) GetName() string {
	if strings.TrimSpace(m.Name) != "" {
		return m.Name
	}
	return "MCP"
}

// Initialize implements integrations.Integration.
func (m *MCPIntegration) Initialize(config map[string]interface{}) error {
	m.config = config
	if name, ok := config["name"].(string); ok {
		m.Name = name
	}

	m.transport = strings.TrimSpace(strings.ToLower(getString(config, "transport")))
	if m.transport == "" {
		m.transport = "stdio"
	}

	switch m.transport {
	case "stdio":
		m.command = strings.TrimSpace(getString(config, "command"))
		if m.command == "" {
			return errors.New("MCP stdio transport requires command (executable to spawn the MCP server)")
		}
		m.args = parseStringSlice(config["args"])
	case "http":
		m.url = strings.TrimSpace(getString(config, "url"))
		if m.url == "" {
			return errors.New("MCP HTTP transport requires url (streamable MCP endpoint)")
		}
	default:
		return fmt.Errorf("unsupported MCP transport %q (use stdio or http)", m.transport)
	}

	m.httpHeaders = parseStringMap(config["http_headers"])
	m.stdioEnv = parseStringMap(config["env"])

	if v, ok := config["disable_standalone_sse"].(bool); ok {
		m.disableSSE = v
	}

	m.operationTimeout = defaultOpTimeout
	if s := strings.TrimSpace(getString(config, "operation_timeout")); s != "" {
		if d, err := time.ParseDuration(s); err == nil && d > 0 {
			m.operationTimeout = d
		}
	}

	m.initialized = true
	return nil
}

// Validate implements integrations.Integration.
func (m *MCPIntegration) Validate() error {
	if !m.initialized {
		return errors.New("MCP integration not initialized")
	}
	switch m.transport {
	case "stdio":
		if m.command == "" {
			return errors.New("MCP command is required for stdio transport")
		}
	case "http":
		if m.url == "" {
			return errors.New("MCP url is required for http transport")
		}
	default:
		return fmt.Errorf("invalid transport %q", m.transport)
	}
	return nil
}

// GetType implements integrations.Integration.
func (m *MCPIntegration) GetType() string {
	return "mcp"
}

// SetDryRun implements integrations.Integration.
func (m *MCPIntegration) SetDryRun(dryRun bool) {
	m.dryRun = dryRun
}

// GetSchema implements integrations.Integration.
func (m *MCPIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "mcp",
		Name:        "MCP",
		Description: "Connect to any Model Context Protocol (MCP) server via stdio or HTTP to list and call tools, resources, and prompts",
		Category:    integrations.IntegrationCategoryAutomation,
		Icon:        "plug",
		Fields: []integrations.IntegrationField{
			{
				Name:        "transport",
				Label:       "Transport",
				Type:        "select",
				Required:    true,
				Default:     "stdio",
				Description: "stdio runs a local command and speaks MCP over stdin/stdout; http uses the streamable HTTP transport",
				Options: []integrations.FieldOption{
					{Value: "stdio", Label: "stdio (subprocess)"},
					{Value: "http", Label: "HTTP (streamable)"},
				},
			},
			{
				Name:        "command",
				Label:       "Command",
				Type:        "text",
				Required:    false,
				Description: "Executable for stdio transport (e.g. npx, uvx, or a binary path)",
				Placeholder: "npx",
			},
			{
				Name:        "args",
				Label:       "Arguments (JSON array)",
				Type:        "textarea",
				Required:    false,
				Description: "JSON array of string arguments for the command, e.g. [\"-y\",\"@modelcontextprotocol/server-filesystem\",\"/tmp\"]",
				Placeholder: `["-y","@scope/some-mcp-server"]`,
			},
			{
				Name:        "env",
				Label:       "Environment (JSON object)",
				Type:        "textarea",
				Required:    false,
				Description: "Optional extra environment variables for the subprocess (string values only), e.g. {\"KEY\":\"value\"}",
			},
			{
				Name:        "url",
				Label:       "HTTP endpoint",
				Type:        "url",
				Required:    false,
				Description: "Streamable MCP HTTP URL when transport is http",
				Placeholder: "https://",
			},
			{
				Name:        "http_headers",
				Label:       "HTTP headers (JSON object)",
				Type:        "textarea",
				Required:    false,
				Description: "Optional headers for HTTP transport (e.g. {\"Authorization\":\"Bearer …\"})",
			},
			{
				Name:        "disable_standalone_sse",
				Label:       "Disable standalone SSE",
				Type:        "boolean",
				Required:    false,
				Default:     false,
				Description: "If true, skip the HTTP GET SSE stream (use when the server does not support it)",
			},
			{
				Name:        "operation_timeout",
				Label:       "Operation timeout",
				Type:        "text",
				Required:    false,
				Default:     "60s",
				Description: "Per-operation timeout (Go duration, e.g. 30s, 2m)",
			},
		},
		Credentials: []integrations.IntegrationCredential{},
		Actions:     m.GetActions(),
	}
}

// GetDefaultSettings implements integrations.Integration.
func (m *MCPIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "0",
		Enabled:        false,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema implements integrations.Integration.
func (m *MCPIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "0",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "0", Label: "Disabled"},
			{Value: "1h", Label: "Every hour"},
			{Value: "6h", Label: "Every 6 hours"},
			{Value: "24h", Label: "Daily"},
		},
		CustomFields: []integrations.IntegrationSettingsField{},
	}
}

// ValidateSettings implements integrations.Integration.
func (m *MCPIntegration) ValidateSettings(settings map[string]interface{}) error {
	_ = settings
	return nil
}

// GetActions implements integrations.Integration.
func (m *MCPIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "mcp_ping",
			Name:        "Ping MCP server",
			Description: "Verify the MCP session initializes and responds to ping",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters:  []integrations.ActionParameter{},
		},
		{
			ID:          "mcp_list_tools",
			Name:        "List tools",
			Description: "List tools exposed by the MCP server",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters:  []integrations.ActionParameter{},
		},
		{
			ID:          "mcp_call_tool",
			Name:        "Call tool",
			Description: "Invoke a tool by name with JSON arguments",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters: []integrations.ActionParameter{
				{Name: "tool_name", Label: "Tool name", Type: "text", Required: true, Description: "Tool name as returned by list tools"},
				{Name: "arguments", Label: "Arguments (JSON)", Type: "json", Required: false, Description: "JSON object of tool arguments", Default: map[string]interface{}{}},
			},
		},
		{
			ID:          "mcp_list_resources",
			Name:        "List resources",
			Description: "List resources exposed by the MCP server",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters:  []integrations.ActionParameter{},
		},
		{
			ID:          "mcp_read_resource",
			Name:        "Read resource",
			Description: "Read a resource by URI",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters: []integrations.ActionParameter{
				{Name: "uri", Label: "URI", Type: "text", Required: true, Description: "Resource URI from list resources"},
			},
		},
		{
			ID:          "mcp_list_prompts",
			Name:        "List prompts",
			Description: "List prompt templates from the MCP server",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters:  []integrations.ActionParameter{},
		},
		{
			ID:          "mcp_get_prompt",
			Name:        "Get prompt",
			Description: "Resolve a prompt template with optional string arguments",
			Category:    "custom",
			EntityTypes: []string{},
			Parameters: []integrations.ActionParameter{
				{Name: "prompt_name", Label: "Prompt name", Type: "text", Required: true, Description: "Name of the prompt"},
				{Name: "arguments", Label: "Arguments (JSON object of strings)", Type: "json", Required: false, Description: "Map of string values for prompt arguments", Default: map[string]interface{}{}},
			},
		},
	}
}

// ExecuteAction implements integrations.Integration.
func (m *MCPIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := m.Validate(); err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	if m.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would run MCP action %s", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	ctx, cancel := context.WithTimeout(ctx, m.operationTimeout)
	defer cancel()

	switch actionID {
	case "mcp_ping":
		return m.actionPing(ctx)
	case "mcp_list_tools":
		return m.actionListTools(ctx)
	case "mcp_call_tool":
		return m.actionCallTool(ctx, params)
	case "mcp_list_resources":
		return m.actionListResources(ctx)
	case "mcp_read_resource":
		return m.actionReadResource(ctx, params)
	case "mcp_list_prompts":
		return m.actionListPrompts(ctx)
	case "mcp_get_prompt":
		return m.actionGetPrompt(ctx, params)
	default:
		return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("unknown MCP action: %s", actionID)}, nil
	}
}

func (m *MCPIntegration) actionPing(ctx context.Context) (*integrations.ActionResult, error) {
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		return s.Ping(ctx, nil)
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "MCP ping OK"}, nil
}

func (m *MCPIntegration) actionListTools(ctx context.Context) (*integrations.ActionResult, error) {
	var data map[string]interface{}
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.ListTools(ctx, nil)
		if err != nil {
			return err
		}
		var err2 error
		data, err2 = resultToMap(res)
		return err2
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "Listed tools", Data: data}, nil
}

func (m *MCPIntegration) actionCallTool(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	name := strings.TrimSpace(getString(params, "tool_name"))
	if name == "" {
		name = strings.TrimSpace(getString(params, "name"))
	}
	if name == "" {
		return &integrations.ActionResult{Success: false, Error: "tool_name is required"}, nil
	}
	args := map[string]interface{}{}
	if raw, ok := params["arguments"]; ok && raw != nil {
		switch x := raw.(type) {
		case map[string]interface{}:
			args = x
		case string:
			if strings.TrimSpace(x) != "" {
				if err := json.Unmarshal([]byte(x), &args); err != nil {
					return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("invalid arguments JSON: %v", err)}, nil
				}
			}
		default:
			b, err := json.Marshal(raw)
			if err != nil {
				return &integrations.ActionResult{Success: false, Error: "could not coerce arguments to JSON"}, nil
			}
			if err := json.Unmarshal(b, &args); err != nil {
				return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("invalid arguments: %v", err)}, nil
			}
		}
	}

	var data map[string]interface{}
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.CallTool(ctx, &mcpsdk.CallToolParams{Name: name, Arguments: args})
		if err != nil {
			return err
		}
		var err2 error
		data, err2 = resultToMap(res)
		return err2
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "Tool call completed", Data: data}, nil
}

func (m *MCPIntegration) actionListResources(ctx context.Context) (*integrations.ActionResult, error) {
	var data map[string]interface{}
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.ListResources(ctx, nil)
		if err != nil {
			return err
		}
		var err2 error
		data, err2 = resultToMap(res)
		return err2
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "Listed resources", Data: data}, nil
}

func (m *MCPIntegration) actionReadResource(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	uri := strings.TrimSpace(getString(params, "uri"))
	if uri == "" {
		return &integrations.ActionResult{Success: false, Error: "uri is required"}, nil
	}
	var data map[string]interface{}
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.ReadResource(ctx, &mcpsdk.ReadResourceParams{URI: uri})
		if err != nil {
			return err
		}
		var err2 error
		data, err2 = resultToMap(res)
		return err2
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "Read resource", Data: data}, nil
}

func (m *MCPIntegration) actionListPrompts(ctx context.Context) (*integrations.ActionResult, error) {
	var data map[string]interface{}
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.ListPrompts(ctx, nil)
		if err != nil {
			return err
		}
		var err2 error
		data, err2 = resultToMap(res)
		return err2
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "Listed prompts", Data: data}, nil
}

func (m *MCPIntegration) actionGetPrompt(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	promptName := strings.TrimSpace(getString(params, "prompt_name"))
	if promptName == "" {
		promptName = strings.TrimSpace(getString(params, "name"))
	}
	if promptName == "" {
		return &integrations.ActionResult{Success: false, Error: "prompt_name is required"}, nil
	}
	argMap := map[string]string{}
	if raw, ok := params["arguments"]; ok && raw != nil {
		switch x := raw.(type) {
		case map[string]interface{}:
			for k, v := range x {
				argMap[k] = fmt.Sprint(v)
			}
		case map[string]string:
			argMap = x
		case string:
			if strings.TrimSpace(x) != "" {
				var tmp map[string]interface{}
				if err := json.Unmarshal([]byte(x), &tmp); err != nil {
					return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("invalid arguments JSON: %v", err)}, nil
				}
				for k, v := range tmp {
					argMap[k] = fmt.Sprint(v)
				}
			}
		default:
			b, err := json.Marshal(raw)
			if err != nil {
				return &integrations.ActionResult{Success: false, Error: "could not coerce arguments"}, nil
			}
			var tmp map[string]interface{}
			if err := json.Unmarshal(b, &tmp); err != nil {
				return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("invalid arguments: %v", err)}, nil
			}
			for k, v := range tmp {
				argMap[k] = fmt.Sprint(v)
			}
		}
	}

	var data map[string]interface{}
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.GetPrompt(ctx, &mcpsdk.GetPromptParams{Name: promptName, Arguments: argMap})
		if err != nil {
			return err
		}
		var err2 error
		data, err2 = resultToMap(res)
		return err2
	})
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{Success: true, Message: "Resolved prompt", Data: data}, nil
}

func (m *MCPIntegration) withSession(ctx context.Context, fn func(*mcpsdk.ClientSession) error) error {
	t, err := m.buildTransport(ctx)
	if err != nil {
		return err
	}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: defaultClientName, Version: defaultClientVersion}, nil)
	session, err := client.Connect(ctx, t, nil)
	if err != nil {
		return err
	}
	defer session.Close()
	return fn(session)
}

func (m *MCPIntegration) buildTransport(ctx context.Context) (mcpsdk.Transport, error) {
	switch m.transport {
	case "stdio":
		cmd := exec.CommandContext(ctx, m.command, m.args...)
		if len(m.stdioEnv) > 0 {
			cmd.Env = mergeEnv(osEnviron(), m.stdioEnv)
		}
		return &mcpsdk.CommandTransport{Command: cmd}, nil
	case "http":
		return &mcpsdk.StreamableClientTransport{
			Endpoint:             m.url,
			HTTPClient:           m.httpClient(),
			DisableStandaloneSSE: m.disableSSE,
		}, nil
	default:
		return nil, fmt.Errorf("invalid transport %q", m.transport)
	}
}

func (m *MCPIntegration) httpClient() *http.Client {
	rt := http.DefaultTransport
	if len(m.httpHeaders) > 0 {
		rt = &headerRoundTripper{headers: m.httpHeaders, rt: http.DefaultTransport}
	}
	return &http.Client{Timeout: m.operationTimeout, Transport: rt}
}

type headerRoundTripper struct {
	headers map[string]string
	rt      http.RoundTripper
}

func (h *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	r := req.Clone(req.Context())
	for k, v := range h.headers {
		r.Header.Set(k, v)
	}
	return h.rt.RoundTrip(r)
}

// GetUsers implements integrations.Integration.
func (m *MCPIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	return nil, nil
}

// GetIssues implements integrations.Integration.
func (m *MCPIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	return nil, nil
}

// GetPullRequests implements integrations.Integration.
func (m *MCPIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	return nil, nil
}

// GetWorkItems implements integrations.Integration.
func (m *MCPIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	return nil, nil
}

// GetNotifications implements integrations.Integration.
func (m *MCPIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	return nil, nil
}

// GetMessages implements integrations.Integration.
func (m *MCPIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	if m.dryRun {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, m.operationTimeout)
	defer cancel()

	var msgs []integrations.GenericMessage
	err := m.withSession(ctx, func(s *mcpsdk.ClientSession) error {
		res, err := s.ListTools(ctx, nil)
		if err != nil {
			return err
		}
		now := time.Now().UTC().Format(time.RFC3339)
		for i, t := range res.Tools {
			msgs = append(msgs, ToGenericMessageFromTool(i, MCPToolSummary{
				Name:        t.Name,
				Description: t.Description,
			}, now))
		}
		return nil
	})
	return msgs, err
}

// GetChannels implements integrations.Integration.
func (m *MCPIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	return nil, nil
}

func init() {
	integrations.RegisterIntegration("mcp", &MCPIntegration{})
}

func osEnviron() []string {
	return os.Environ()
}

func mergeEnv(base []string, extra map[string]string) []string {
	out := append([]string(nil), base...)
	for k, v := range extra {
		out = append(out, fmt.Sprintf("%s=%s", k, v))
	}
	return out
}

func getString(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case fmt.Stringer:
		return x.String()
	default:
		return fmt.Sprint(x)
	}
}

func parseStringSlice(v interface{}) []string {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case []string:
		return x
	case []interface{}:
		var out []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return nil
		}
		var arr []string
		if err := json.Unmarshal([]byte(s), &arr); err != nil {
			return nil
		}
		return arr
	default:
		return nil
	}
}

func parseStringMap(v interface{}) map[string]string {
	if v == nil {
		return nil
	}
	switch x := v.(type) {
	case map[string]string:
		return x
	case map[string]interface{}:
		out := make(map[string]string)
		for k, val := range x {
			if s, ok := val.(string); ok {
				out[k] = s
			} else if val != nil {
				out[k] = fmt.Sprint(val)
			}
		}
		return out
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return nil
		}
		var m map[string]string
		if err := json.Unmarshal([]byte(s), &m); err != nil {
			return nil
		}
		return m
	default:
		return nil
	}
}

func resultToMap(v any) (map[string]interface{}, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	return m, nil
}
