#!/usr/bin/env sh
set -eu

echo "[1/3] Building image..."
docker compose build mcp

echo "[2/3] Verifying binary is runnable..."
VERSION_OUTPUT="$(docker compose run --rm --no-deps mcp --version)"
case "$VERSION_OUTPUT" in
  *google-slides-go-mcp*) ;;
  *)
    echo "Version output did not include expected binary name."
    echo "$VERSION_OUTPUT"
    exit 1
    ;;
esac

echo "[3/3] Verifying MCP initialize + tools/list..."
MCP_OUTPUT="$(
cat <<'EOF' | docker compose run --rm --no-deps -T mcp
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"docker-smoke","version":"0.1.0"}}}
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
EOF
)"

case "$MCP_OUTPUT" in
  *\"protocolVersion\"*) ;;
  *)
    echo "Initialize response missing protocolVersion."
    echo "$MCP_OUTPUT"
    exit 1
    ;;
esac

case "$MCP_OUTPUT" in
  *slides_*) ;;
  *)
    echo "Tools list response missing slides tools."
    echo "$MCP_OUTPUT"
    exit 1
    ;;
esac

echo "Docker Compose smoke test passed."
