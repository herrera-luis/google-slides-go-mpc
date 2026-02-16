# Claude Code Instructions for google-slides-go-mcp

This document contains project-specific instructions for working on the Slides-focused MCP server.

## Project Overview

`google-slides-go-mcp` is a Go-based MCP server dedicated to Google Slides.
It includes:

- Slides tools and Markdown-to-Slides conversion (`slides/`)
- OAuth and multi-account support (`auth/`, `accounts/`)
- MCP protocol server (`server/`, `main.go`)
- Configuration (`config/`, `config.example.json`)

## Development Guidelines

### Important Rules

- NEVER create standalone test/demo programs
- Test features through MCP tools and existing tests
- Follow existing Go patterns and error wrapping conventions
- Never log OAuth tokens or secrets

### Testing

Before committing changes, run:

```bash
go test ./...
go fmt ./...
```

### Build

```bash
go build -o google-slides-go-mcp .
```

## Service Status

### Implemented

- Slides service (`slides/`)
- Account management (`accounts/`)
- Multi-account OAuth (`auth/`)

## Common Tasks

### Add a Slides Tool

1. Add tool definition in `slides/tools.go` or `slides/multi_account.go`
2. Implement handling in `HandleToolCall()`
3. Add/update client methods in `slides/client.go`
4. Update `README.md` documentation

### Dependencies

```bash
go get -u ./...
go mod tidy
```

## Security Notes

- Store token files with `0600` permissions
- Validate tool inputs before API calls
- Use context-aware API calls and return wrapped errors

## OAuth and Runtime Notes

- Account tokens are stored in `~/.google-slides-go-mcp-accounts/`
- Legacy single-account token path is `~/.google-slides-go-mcp-token.json`
- Redirect URI must match `http://localhost:8080/callback`

## File Structure Reference

```text
.
├── accounts/       # Account management tools
├── auth/           # OAuth and account/session management
├── config/         # Configuration loading and validation
├── server/         # MCP protocol server implementation
├── slides/         # Google Slides tools and markdown conversion
└── main.go         # Entry point
```

## Google Slides Guidelines

### Font Rule

For code text in Slides, always use `Courier New` (not `Courier`).

### Layout Selection

- `TITLE`: heading-only slides (title/section slides)
- `TITLE_AND_BODY`: normal mixed-content slides
- `TITLE_ONLY`: slides with tables/images for extra space

### Images in Markdown

- Syntax: `![alt text](image_url)`
- Rendered centered, 50% slide size
- Alt text becomes caption

## Release Notes

If you update release packaging, keep binary/package naming aligned with:

- Project name: `google-slides-go-mcp`
- Binary name: `google-slides-go-mcp`
