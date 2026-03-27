package mcp

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestToGenericMessageFromTool(t *testing.T) {
	msg := ToGenericMessageFromTool(0, MCPToolSummary{Name: "read_file", Description: "Read a path"}, "2025-01-01T00:00:00Z")
	require.Equal(t, "mcp-tool-0-read_file", msg.ID)
	require.Equal(t, "mcp", msg.Source)
	require.Equal(t, "mcp_tool", msg.Type)
	require.Contains(t, msg.Content, "read_file")
	require.Equal(t, "read_file", msg.Metadata["tool"])
}
