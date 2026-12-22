---
name: mcp-cli-ent
description: Interact with Model Context Protocol (MCP) servers using the mcp-cli-ent command-line client. Use when listing servers, checking tool schemas, calling tools, or managing persistent browser sessions.
---

# MCP CLI-Ent

A Go-based standalone CLI client for Model Context Protocol (MCP) servers. Agent-first: JSON output by default, structured for programmatic consumption.

## Quick Start

```bash
# Discover all available tools (compact index: name + description per tool)
mcp-cli-ent

# List tools from a specific server (full JSON with params, call examples)
mcp-cli-ent list-tools context7

# Search for a tool across all servers
mcp-cli-ent --search "wiki"

# Call a tool (JSON result on stdout)
mcp-cli-ent call brave-search brave_web_search '{"query":"gemini models"}'

# Save binary results to files instead of stdout
mcp-cli-ent call chrome-devtools take_screenshot --out-dir ./shots

# Human-readable terminal output (terse, 1 line per tool)
mcp-cli-ent list-tools context7 --human

# Expanded human output (desc, params, call example)
mcp-cli-ent list-tools context7 --human --verbose
```

## Output Modes

### Bare invocation: Compact Discovery Index

Running `mcp-cli-ent` with no args returns a compact index wrapped in a `meta` envelope: `servers` holds the tools (one `name` + `description` per tool, grouped by server), and `meta.errors` lists any server that failed to fetch (skipped, connect failure, or list failure). `meta` is omitted entirely when every server succeeds. No params, no call examples, no schema here. Use `list-tools <server>` when ready to call.

```json
{
  "servers": {
    "context7": [
      { "name": "resolve-library-id", "description": "Resolves a package name to a Context7 library ID" },
      { "name": "query-docs", "description": "Retrieves up-to-date documentation and code examples" }
    ],
    "deepwiki": [
      { "name": "read_wiki_structure", "description": "Get documentation topics for a GitHub repository" }
    ]
  }
}
```

With a failing server the reason appears in `meta.errors` on stdout only (default mode prints nothing to stderr):

```json
{
  "meta": {
    "errors": {
      "deepwiki": "skipped: recently failed; retry in 4m49s or use --refresh"
    }
  },
  "servers": {
    "context7": [
      { "name": "resolve-library-id", "description": "Resolves a package name to a Context7 library ID" }
    ]
  }
}
```

### `list-tools <server>`: Full Tool Details

Returns full JSON with `name`, `description`, `params`, `call` per tool.

```json
[
  {
    "name": "resolve-library-id",
    "description": "Resolves a package/product name...",
    "params": ["libraryName", "query"],
    "call": "mcp-cli-ent call context7 resolve-library-id '{\"libraryName\":\"...\", \"query\":\"...\"}'"
  }
]
```

### `call`: Tool Result Output

`call` writes JSON to stdout by default, untruncated: `{"content": [...], "structuredContent": {...}, "isError": false}`. `isError` is always present. `structuredContent` appears when the server returns it. Text content is never truncated, and base64 content stays inline unless you pass an output flag.

- Exit code is non-zero when `isError` is true or when the call fails (server missing, disabled, transport error, invalid arguments).
- With `isError: true`, stdout still carries the full result JSON. Callers can parse stdout and check the exit code.
- Failure errors in JSON mode use the structured envelope on stdout: `{"error": true, "error_code": "...", "error_description": "..."}`. Codes: `invalid_arguments`, `server_not_found`, `server_disabled`, `client_error`, `call_failed`, `output_failed`.
- `--human` switches to the terse terminal display. Do not use it from scripts.
- `--out <file>` writes one binary content block to that file. It fails if the result has zero or more than one binary block.
- `--out-dir <dir>` writes every binary content block to `content-<index><ext>` in that directory. Blocks are saved as `content-1.png`, `content-2.jpg`, and so on.
- With `--out` or `--out-dir`, each saved block replaces `data`/`blob` with `savedTo` and `size` in the JSON, so stdout never carries base64 payloads. Invalid base64 fails the call.
- `--out` and `--out-dir` are mutually exclusive.

```bash
# Compose calls in bash: parse JSON, check exit code
mcp-cli-ent call context7 query-docs '{"context7CompatibleLibraryID":"/org/project","query":"hooks"}' | jq -r '.content[0].text'

# Save an image and read its path from JSON
mcp-cli-ent call chrome-devtools take_screenshot --out-dir /tmp/shots | jq -r '.content[0].savedTo'
```

### `--human`: Terminal Output

Terse by default (1 line per tool). `--human --verbose` expands to 4-line format (name, desc, params, call).

### `--verbose` (JSON mode): Adds full `schema` field with complete `inputSchema`.

### Error responses

A completely empty result (no tools anywhere, or no search match) returns a top-level structured error:

```json
{ "error": true, "error_code": "no_match", "error_description": "No tools matching 'wiki' found" }
{ "error": true, "error_code": "no_tools", "error_description": "No tools found on any server" }
```

Per-server fetch failures (a server skipped, refused to connect, or timed out) do not use this shape. They are reported inline in `meta.errors` of the normal envelope (see above), with the other servers still returned in `servers`.

## Flags

| Flag | Description |
|------|-------------|
| `--search <query>` | Filter tools by name or description (case-insensitive). Works in both JSON and human modes. |
| `--human` | Switch from JSON to human-readable terminal output. |
| `-v, --verbose` | JSON: include full `schema`. Human: expanded 4-line format. |
| `--refresh` | Force refresh tools cache. |
| `--clear-cache` | Clear tools cache. |
| `--config <path>` | Custom config file path. |
| `--timeout <sec>` | Request timeout (default 30). |
| `--out <file>` | `call` only: write a single binary content block to this file. |
| `--out-dir <dir>` | `call` only: write all binary content blocks to this directory. |

## Protocol Era (Dual-Era 2026-07-28)

Each server speaks one of two MCP eras, auto-detected per server on first contact: **modern** (2026-07-28 stateless protocol, per-request `_meta`) or **legacy** (`initialize` handshake). This is transparent to tool calls. Override it per server in `mcp_servers.json` with `protocolVersion`: `"auto"` (default), `"2026-07-28"`, or a legacy date like `"2025-11-25"`. See the project README for the full field reference.

## Workflows

### 1. Tool Discovery & Execution
- [ ] Run `mcp-cli-ent` to get compact discovery index (all servers, all tools).
- [ ] Filter with `--search "keyword"` to find specific capabilities.
- [ ] Run `mcp-cli-ent list-tools <server>` for full params and call examples.
- [ ] Use `--verbose` to get full parameter schemas when needed.
- [ ] Execute: `mcp-cli-ent call <server> <tool> '<json-args>'`.
- [ ] Ensure integers, booleans, arrays are unquoted in JSON payload (`0`, `true`, `[]`).

### 2. Session Management
Set `"persistent": true` on any server in `mcp_servers.json` to keep one daemon-managed session across CLI invocations. This avoids a process spawn and MCP handshake per `call`, not only for browsers. Browser-based servers (Chrome DevTools, Playwright) also need it for stateful page sessions:
- [ ] Check sessions: `mcp-cli-ent session list`
- [ ] Start persistent session: `mcp-cli-ent session start <server-name>`
- [ ] Call tool (auto-routed through session): `mcp-cli-ent call <server> <tool> '<args>'`
- [ ] Stop session: `mcp-cli-ent session stop <server-name>`

### 3. Daemon Management
Background daemon persists sessions across CLI invocations:
- [ ] Check state: `mcp-cli-ent daemon status`
- [ ] Start: `mcp-cli-ent daemon start`
- [ ] Stop: `mcp-cli-ent daemon stop`
- [ ] Logs: `mcp-cli-ent daemon logs`
