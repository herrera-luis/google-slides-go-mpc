# google-slides-go-mcp

A focused Model Context Protocol (MCP) server for Google Slides with multi-account authentication support.

## What This Repository Includes

- Google Slides tooling (`slides/`)
- Multi-account OAuth and account management (`auth/`, `accounts/`)
- MCP server runtime (`server/`, `main.go`)
- Configuration and setup helpers (`config/`, `config.example.json`)

## Prerequisites

1. Google Cloud project
2. OAuth 2.0 Desktop App credentials
3. Google Slides API enabled
4. Go 1.24+ (for local builds)

## Quick Start

1. Copy `config.example.json` to `config.json`
2. Set OAuth credentials as environment variables:

```bash
export GOOGLE_CLIENT_ID="your-client-id.apps.googleusercontent.com"
export GOOGLE_CLIENT_SECRET="your-client-secret"
```
3. Build and run:

```bash
go build -o google-slides-go-mcp .
./google-slides-go-mcp
```

On first run, authenticate via browser. Tokens are stored in `~/.google-slides-go-mcp-accounts/`.

For Cursor MCP integration, use `CURSOR_MCP_SETUP.md`.

## Available Tools

### Account tools

- `accounts_list`
- `accounts_details`
- `accounts_add`
- `accounts_remove`
- `accounts_refresh`

### Slides tools

- `slides_presentation_create`
- `slides_presentation_get`
- `slides_presentations_list_all_accounts`
- `slides_slide_create`
- `slides_slide_delete`
- `slides_slide_duplicate`
- `slides_markdown_create`
- `slides_markdown_update`
- `slides_markdown_append`
- `slides_add_text`
- `slides_add_image`
- `slides_add_table`
- `slides_add_shape`
- `slides_set_layout`
- `slides_export_pdf`
- `slides_share`

## Configuration

The server loads config from (first match wins):

1. `config.json`
2. `config.local.json`
3. `~/.google-slides-go-mcp/config.json`
4. `/etc/google-slides-go-mcp/config.json`

Environment variables:

- `GOOGLE_CLIENT_ID`
- `GOOGLE_CLIENT_SECRET`
- `GOOGLE_REDIRECT_URI`
- `GOOGLE_TOKEN_FILE`
- `DISABLE_ACCOUNTS`
- `DISABLE_SLIDES`
- `LOG_LEVEL`

## Development

```bash
go fmt ./...
go test ./...
```

## Docker Local Run

Build and run:

```bash
make docker-build
make docker-up
```

Validate container behavior with the smoke test:

```bash
make docker-test
```

Stop containers:

```bash
make docker-down
```