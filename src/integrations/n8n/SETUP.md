# n8n integration

## Overview

This package implements the Caravela `integrations.Integration` contract for [n8n](https://n8n.io): it lists workflows and executions via the n8n public REST API (`/api/v1`) and maps them to generic work items and error notifications. The `trigger_webhook` action POSTs JSON to any URL (typically an n8n **Webhook** node URL).

## Setup

1. Copy `.env.example` to `.env` in this directory (or set variables in your shell).
2. Set:
   - **`N8N_BASE_URL`** — Root URL of your instance (self-hosted or n8n Cloud), e.g. `https://your-name.app.n8n.cloud`. Do not include `/api/v1`.
   - **`N8N_API_KEY`** — Created in n8n under **Settings → n8n API**. Requests use the `X-N8N-API-KEY` header.

3. Initialize in code (or via Caravela service config) with:

```go
err := integration.Initialize(map[string]interface{}{
    "base_url": os.Getenv("N8N_BASE_URL"),
    "api_key":  os.Getenv("N8N_API_KEY"),
})
```

## API requirements

- Public REST API must be enabled on the instance.
- The API key needs permission to **list workflows** and **list executions** (Enterprise may scope keys).

## Local development

From this directory:

```bash
make fmt test
# or
make setup-env   # refreshes .env.example template
```

Unit tests use `httptest` and do not call a real n8n server.

## Files

| File        | Role                                      |
|------------|-------------------------------------------|
| `n8n.go`   | HTTP client, fetch, actions, registration |
| `mapper.go`| n8n rows → `GenericWorkItem` / notifications |
| `n8n_test.go` | Tests                                 |
| `Makefile` | fmt, test, build, setup-env               |
