# MCP integration

## Overview

This package implements the Caravela `integrations.Integration` contract for **any** [Model Context Protocol](https://modelcontextprotocol.io) server: it connects over **stdio** (local subprocess) or **streamable HTTP**, exposes protocol operations as **actions** (list/call tools, resources, prompts, ping), and optionally **fetches** tool listings into generic messages.

## Setup

1. Copy `.env.example` to `.env` in this directory (or set variables in your shell) for local experiments.
2. Configure the service in Caravela with settings that match your transport:

**stdio**

- **`transport`**: `stdio`
- **`command`**: Executable to spawn the MCP server (e.g. `npx`, `uvx`, or a binary path).
- **`args`**: JSON array of string arguments, e.g. `["-y","@modelcontextprotocol/server-filesystem","/path"]`.
- **`env`**: Optional JSON object of extra environment variables for the subprocess.

**HTTP (streamable)**

- **`transport`**: `http`
- **`url`**: Streamable MCP endpoint URL.
- **`http_headers`**: Optional JSON object (e.g. `Authorization`).
- **`disable_standalone_sse`**: Set `true` if the server does not support the GET SSE stream.

3. Initialize in code (or via Caravela service config), for example from env:

```go
err := integration.Initialize(map[string]interface{}{
    "transport": os.Getenv("MCP_TRANSPORT"),
    "command":   os.Getenv("MCP_COMMAND"),
    "args":      parseJSONSlice(os.Getenv("MCP_ARGS")), // your helper
    "url":       os.Getenv("MCP_HTTP_URL"),
})
```

## Requirements

- Uses the official Go SDK [`github.com/modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk) (see repo root `go.mod` for the Go version).
- Stdio servers must speak MCP over stdin/stdout; HTTP servers must implement the streamable HTTP transport expected by the SDK.

## Local development

From this directory:

```bash
make fmt test
# or
make setup-env   # refreshes .env.example template
```

Unit tests do not start a real MCP server; they cover config validation, dry-run actions, parsers, and mapping helpers.

## Files

| File         | Role |
|--------------|------|
| `mcp.go`     | Integration type, transport, session, actions, fetch, registration |
| `mapper.go`  | MCP tool summary → `GenericMessage` for fetch |
| `mcp_test.go`| Tests |
| `mapper_test.go` | Mapper tests |
| `Makefile`   | fmt, test, build, setup-env |
| `.env.example` | Template for local env-based config |
