package mcp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMCPIntegration_Initialize_StdioMissingCommand(t *testing.T) {
	m := &MCPIntegration{}
	err := m.Initialize(map[string]interface{}{"transport": "stdio"})
	require.Error(t, err)
}

func TestMCPIntegration_Initialize_HTTPMissingURL(t *testing.T) {
	m := &MCPIntegration{}
	err := m.Initialize(map[string]interface{}{"transport": "http"})
	require.Error(t, err)
}

func TestMCPIntegration_Validate_OK_Stdio(t *testing.T) {
	m := &MCPIntegration{}
	err := m.Initialize(map[string]interface{}{
		"transport": "stdio",
		"command":   "echo",
		"args":      []string{},
	})
	require.NoError(t, err)
	require.NoError(t, m.Validate())
}

func TestMCPIntegration_Validate_OK_HTTP(t *testing.T) {
	m := &MCPIntegration{}
	err := m.Initialize(map[string]interface{}{
		"transport": "http",
		"url":       "https://example.com/mcp",
	})
	require.NoError(t, err)
	require.NoError(t, m.Validate())
}

func TestMCPIntegration_ExecuteAction_DryRun(t *testing.T) {
	m := &MCPIntegration{}
	require.NoError(t, m.Initialize(map[string]interface{}{
		"transport": "stdio",
		"command":   "true",
	}))
	m.SetDryRun(true)
	res, err := m.ExecuteAction(context.Background(), "mcp_list_tools", nil)
	require.NoError(t, err)
	require.True(t, res.Success)
	require.Contains(t, res.Message, "DRY RUN")
}

func TestMCPIntegration_ParseStringSlice_JSONString(t *testing.T) {
	got := parseStringSlice(`["-y","pkg"]`)
	require.Equal(t, []string{"-y", "pkg"}, got)
}

func TestMCPIntegration_ParseStringMap_JSONString(t *testing.T) {
	got := parseStringMap(`{"A":"b"}`)
	require.Equal(t, map[string]string{"A": "b"}, got)
}
