# Cursor MCP Setup

This guide is the canonical reference for configuring `google-slides-go-mcp` as an MCP server in Cursor.

## 1) Build the server binary

From the project root:

```bash
go build -o google-slides-go-mcp .
```

## 2) Prepare runtime config

Export OAuth credentials in your shell:

```bash
export GOOGLE_CLIENT_ID="your-client-id.apps.googleusercontent.com"
export GOOGLE_CLIENT_SECRET="your-client-secret"
```

Create `config.json` in the project root (or in `~/.google-slides-go-mcp/config.json`).

You can start from:

```bash
cp config.example.json config.json
```

## 3) Add the MCP server in Cursor

Add this server definition in Cursor MCP settings:

```json
{
  "mcpServers": {
    "google-slides-go-mcp": {
      "command": "/absolute/path/to/google-slides-go-mcp/google-slides-go-mcp",
      "cwd": "/absolute/path/to/google-slides-go-mcp"
    }
  }
}
```

Use absolute paths for both `command` and `cwd`.

## 4) Restart Cursor

Restart Cursor so the MCP server is reloaded.

## 5) Validate the connection

Try a tool call in Cursor MCP chat, for example:

- `accounts_list`
- `slides_presentation_create`

If this is your first run, complete OAuth authentication in the browser.

## Troubleshooting

- Binary not found: verify the absolute path in `command`.
- No tools listed: confirm `config.json` exists and is valid JSON.
- Auth failures: follow `OAUTH_SETUP.md`.
