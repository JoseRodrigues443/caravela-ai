package mcp

import (
	"fmt"
	"strings"

	"caravela-ai/src/integrations"
)

// MCPToolSummary holds the MCP tool fields needed to build a generic message.
type MCPToolSummary struct {
	Name        string
	Description string
}

// ToGenericMessageFromTool maps a tool from tools/list to a GenericMessage for scheduled fetch ingestion.
func ToGenericMessageFromTool(index int, t MCPToolSummary, createdAtRFC3339 string) integrations.GenericMessage {
	id := fmt.Sprintf("mcp-tool-%d-%s", index, t.Name)
	meta := map[string]string{
		"kind": "mcp_tool",
		"tool": t.Name,
	}
	lines := []string{"MCP tool (from scheduled fetch)"}
	if t.Name != "" {
		lines = append(lines, "Name: "+t.Name)
	}
	if t.Description != "" {
		lines = append(lines, t.Description)
	}
	return integrations.GenericMessage{
		ID:        id,
		Content:   strings.Join(lines, "\n"),
		CreatedAt: createdAtRFC3339,
		Source:    "mcp",
		Type:      "mcp_tool",
		Metadata:  meta,
	}
}
