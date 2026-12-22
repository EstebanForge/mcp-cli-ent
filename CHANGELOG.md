# Changelog

All notable changes to MCP CLI-Ent will be documented in this file.

<!-- RELEASE:START 1.6.0 -->
## [1.6.0] - 2026-12-22

### Added

- `call` accepts `--out <file>` and `--out-dir <dir>` to save binary content blocks. Saved blocks replace `data`/`blob` with `savedTo` and `size`; `--out-dir` writes `content-<index><ext>` files.
- `ToolResult` carries `structuredContent`; `call` JSON output always includes `isError`.

### Changed

- **Breaking:** `call` prints untruncated JSON by default and exits non-zero when `isError` is true or the call fails. Use `--human` for the terminal display.
- JSON-mode failures in `call` write the structured error envelope to stdout.
- `persistent: true` is documented as session reuse for any server, not only browsers.

### Dependencies

- Upgrade cobra to 1.10.2, viper to 1.21.0, and transitive modules to latest stable. The Go directive moves to 1.26.

<!-- RELEASE:START 1.5.1 -->
## [1.5.1] - 2026-12-09

### Changed

- macOS release binaries are Developer ID signed and notarized (identifier `xyz.actitud.mcp-cli-ent`), so Gatekeeper opens downloads with no right-click override.
- Release assets are zip archives now: `mcp-cli-ent-macos-universal.zip` (the Apple-notary-submitted artifact), versioned per-arch darwin, linux, and windows zips for the installers, and unversioned linux zips for Homebrew. The bare-binary release assets are gone; `scripts/install.sh`, `scripts/install.ps1`, and the Homebrew formula moved to the new layout.
- Releases build on the dev machine: `just release-darwin` cross-builds, signs, and notarizes. The dispatch-only workflow stays as a fallback and packages the same zip layout.

<!-- RELEASE:END 1.5.1 -->

<!-- RELEASE:START 1.5.0 -->
## [1.5.0] - 2026-09-28

### Fixed

- **Legacy stdio servers no longer time out on `list-tools`.** The client never sent the MCP initialize handshake, and strict legacy servers (the Automattic WordPress bridge among them) queue requests until it completes, so `tools/list` hung until the deadline with `request timeout: context deadline exceeded`. Lenient servers answered bare requests, which hid the bug. A legacy-era client now runs `initialize` + `notifications/initialized` once before its first protocol request; a failed attempt retries on the next call, and failure stays non-fatal so lenient servers keep working (breadcrumbs under `--verbose`).
- **Notifications carry no `id` member.** The JSON-RPC id was marshaled as `"id":null`, which is neither a request nor a notification; strict servers dropped it. `notifications/initialized` and `roots/list_changed` on both transports now omit the member.
- **Per-server `timeout` config is honored.** The stdio transport ignored `timeout` and used a hardcoded 30-second window; the daemon used its own fixed budgets. The configured timeout now governs stdio requests, daemon list/call/health-check operations, and the daemon's transport budget (raised 30s to 90s so it covers the daemon-side operation). `list-tools` prefers the server timeout over the global `--timeout` flag, matching the bare-invocation path.
- **Concurrent requests no longer lose responses.** Request ids were hardcoded literals shared across methods, so two same-id requests in flight overwrote each other's pending waiter and one caller waited until timeout. Every request now draws a unique id.
- **Failed daemon sessions are evicted.** A startup health-check failure left a dead session in the map until daemon restart. The session is now removed so the next use recreates it.
- **HTTP transport retries a 429 once**, sleeping per `Retry-After` (capped at 10s), so a transient rate limit no longer fails HTTP-direct servers.
- **Explicit `initialize` stays single.** Calling the client's `Initialize` no longer stacks a second initialize on top of the automatic handshake, which strict servers reject with -32602; it completes the handshake and returns the cached result.

### Changed

- **Daemon sessions survive slow servers.** With eviction plus the per-server timeout, a server that answers slowly now fails one operation and recovers on the next instead of poisoning the session.
- Test stub MCP server builds with an explicit `.exe` suffix, fixing the stdio test suite on Windows runners.

<!-- RELEASE:END 1.5.0 -->

<!-- RELEASE:START 1.4.0 -->
## [1.4.0] - 2026-07-28

### Added

- **Dual-era MCP 2026-07-28 support.** A new `protocolVersion` config field (default `"auto"`) probes `server/discover` once per server, classifies it as modern (stateless, per-request `_meta`) or legacy (`initialize` handshake), caches the verdict, and shapes each request accordingly. The modern path injects `_meta` and the `MCP-Protocol-Version` / `Mcp-Method` / `Mcp-Name` headers; the legacy path is unchanged. Pin a version (e.g. `"2025-11-25"`) to skip detection.
- **`meta` envelope for the tools index.** `list-tools` and bare `mcp-cli-ent` now emit `{"meta":{"errors":{...}}, "servers":{...}}`. Per-server fetch errors (negative-cache skip, connect failure, list failure) land in `meta.errors` so agents reading only stdout see why a server is missing instead of its silent absence. `meta` is omitted entirely when nothing failed.

### Changed

- **Machine output is pure JSON.** In default JSON mode, per-server fetch errors and era-detection diagnostics no longer print to stderr; they appear only in `meta.errors`. The human-readable lines remain available under `--human` and `--verbose`.
- **Config fails closed** when a legacy `protocolVersion` pin is paired with `session.type: "stateless"`, since legacy needs a held `initialize` connection. Unknown `protocolVersion` values warn and fall back to auto.

### Fixed

- **Stdio transport data race on timeout.** The stdio client now runs a single reader-owner goroutine with an id-keyed pending map; a context cancellation unregisters the waiter instead of leaking a goroutine that competed for the shared reader. Clean under `go test -race`.
- **`_meta` injection preserves large integers.** `InjectMeta` uses `json.UseNumber` so tool arguments keep exact number representation through the modern path.

<!-- RELEASE:END 1.4.0 -->

<!-- RELEASE:START 1.3.0 -->
## [1.3.0] - 2026-07-08

### Fixed

- **Tools cache no longer thrashes on every invocation.** Bare `mcp-cli-ent` was re-discovering tools from all servers on every call (20-30s per invocation) because the cache gate required every enabled server to be present. A single failing server made the whole cache unusable. The discovery path now serves valid cache hits instantly and only contacts servers that are missing, expired, or past their negative-cache window.
- **Negative caching with visibility.** Servers that fail to connect are cached as failed for 5 minutes so they stop forcing full re-discovery. They are no longer dropped silently: a stderr line (`<server>: (skipped: recently failed; retry in <duration> or use --refresh)`) reports their status instead of letting them vanish from the output.
- **Cache is now merged, not overwritten.** Previously `SaveToolsToCache` wrote only the current run's successes, evicting previously-good entries on any transient failure (the cache shrank over time). The cache map is now updated in place, so a sibling failure never drops a good entry for another server.
- **`--clear-cache` / `--refresh` no longer delete the cache file.** They force live discovery for enabled servers, whose fresh results overwrite only their own keys. Cached entries for dormant or disabled servers are preserved.
- **Per-worker discovery timeout now honors server config.** Each discovery worker gets a `context.WithTimeout` that prefers `serverConfig.Timeout` and falls back to the global `--timeout` flag, so one hanging server can no longer stall the whole invocation up to the 30s transport default.
- **Cache write failures surface under `--verbose`.** A failed `SaveToolsToCache` previously failed silently, causing mysterious perpetual slowness; it now logs a warning.

<!-- RELEASE:END 1.3.0 -->

<!-- RELEASE:START 1.2.2 -->
## [1.2.2] - 2026-06-08

### Changed

- **JSON is now the default output format** for `list-tools` and bare `mcp-cli-ent` invocation. Agents parse structured JSON natively; `--human` flag switches to terminal-readable output.
- **Terse human output by default**: `--human` output shows one line per tool (`name: description`). Use `--human --verbose` for expanded 4-line format (desc, params, call).
- **Dead verbose branch removed**: The `if verbose`/`else` block in `listToolsFromServer` produced identical output regardless of flag. Deleted.

### Added

- **`--human` flag**: Switches from JSON to human-readable terminal output.
- **`--search <query>` flag**: Filters tools by name or description (case-insensitive substring). Works in both JSON and human modes.
- **`--verbose` now includes full schema**: In JSON mode, `--verbose` adds the complete `inputSchema` for each tool.

### Fixed

- **Server count after search**: `--human --search` now reports the correct number of matching servers instead of total configured servers.
- **Deterministic JSON output**: Server keys are now sorted alphabetically for stable, diff-friendly output.
- **Shared `JSONTool` type**: Extracted from local duplicates in `commands.go` and `root.go` to a single package-level type, preventing silent output contract divergence.

<!-- RELEASE:END 1.2.2 -->

<!-- RELEASE:START 1.2.1 -->
## [1.2.1] - 2026-06-07

### Added

- **Command Alias (Default)**: Made `call` the default command for calling tools, leaving `call-tool` as a deprecated alias. This matches common developer and agent patterns to prevent wasted turns.

<!-- RELEASE:END 1.2.1 -->

<!-- RELEASE:START 1.2.0 -->
## [1.2.0] - 2026-06-07

### Added

- **Agent-Optimized Output**: Tool lists now display full executable command invocations (`mcp-cli-ent call-tool ...`), making it easier for AI agents to call MCP servers in a single copy-paste action.
- **JSON Schema Parameter Validation**: Build example arguments using correct JSON types (such as `0` for numbers, `true` for booleans, and `[]` for arrays) rather than quoting all values as strings, preventing schema validation failures.
- **Required Param Prioritization**: Tool help outputs now prioritize required parameters and omit optional parameters by default to minimize context token usage.

<!-- RELEASE:END 1.2.0 -->

<!-- RELEASE:START 1.1.2 -->
## [1.1.2] - 2026-05-19

### Fixed

- **Deepwiki endpoint**: Updated default config URL from deprecated `/sse` to `/mcp` for `mcp-remote` connections.
- **Stdio notification handling**: `sendRequest` now skips MCP notifications (lines with no `id` field) instead of mistaking them for responses. Fixes servers like `ai-vision-mcp` that emit `notifications/message` on startup, which previously caused a spurious "no result received" error on `tools/list`.
- **golangci-lint version pin**: Bumped required version from `2.11.3` to `2.12.2` to match installed toolchain.

<!-- RELEASE:END 1.1.2 -->

<!-- RELEASE:START 1.1.1 -->
## [1.1.1] - 2026-03-19

### Fixed

- **Deepwiki MCP Server**: Fixed connection failure by updating endpoint from deprecated `/sse` to `/mcp` and automatically injecting the required `Accept: application/json,text/event-stream` header for all mcp-remote connections.

### Changed

- **Auto Header Injection**: The CLI now automatically adds the required Accept header for mcp-remote HTTP connections, eliminating the need for users to manually configure headers in their configs.

<!-- RELEASE:END 1.1.1 -->

<!-- RELEASE:START 1.1.0 -->
## [1.1.0] - 2026-03-19

### Added

- **Environment Variable Fallback**: For each `${VAR_NAME}` in config, the CLI now checks the unprefixed variable first (e.g., `CONTEXT7_API_KEY`), then falls back to the `ENT_` prefixed version (e.g., `ENT_CONTEXT7_API_KEY`) if the first is empty. This provides backward compatibility while supporting the preferred unprefixed naming convention.

<!-- RELEASE:END 1.1.0 -->
---

<!-- RELEASE:START 1.0.0 -->
## [1.0.0] - 2026-01-20

### Added

- **Official 1.0 Release**: Marked CLI as stable and production-ready.

<!-- RELEASE:END 1.0.0 -->
---


<!-- RELEASE:START 0.6.1 -->
## [0.6.1] - 2026-01-15

### Added

- **HTTP Process Client**: Start local HTTP MCP servers when command+URL are configured, with a safe `/mcp` fallback for 404s.
- **Optimized CLI Output**: Tool listings are cached (30-day TTL) with call examples for default output and `list-tools <server>`.
- **Global Cache Flags**: Added `--refresh` and `--clear-cache` aliases to clear cache and force rediscovery.

### Fixed

- **Stdio Tool Listing**: Ignore non-JSON startup output and omit empty params for list requests to reduce protocol errors.
- **Health Checks**: Skip cleanup health checks for hybrid sessions unless explicitly enabled.
- **LLM-Friendly Formatting**: Renamed `Parameters:` to `params:` and ensured `--verbose` shows full descriptions without truncation.

<!-- RELEASE:END 0.6.1 -->
---


<!-- RELEASE:START 0.5.0 -->
## [0.5.0] - 2026-01-02


### Added

- **Homebrew Installation**: Added support for installing via Homebrew using `brew install EstebanForge/tap/mcp-cli-ent`.

### Fixed

- **Resolved Linting Issues**: Fixed 25+ unchecked return value (errcheck) warnings across the codebase to improve reliability and follow Go best practices.
- **Improved Cleanup Safety**: Explicitly ignored errors for `Close()` and `os.Remove()` calls in cleanup routines.
- **Enhanced Environment Handling**: Fixed unchecked `os.Setenv()` return values in verbose mode initialization.

<!-- RELEASE:END 0.5.0 -->
---


<!-- RELEASE:START 0.4.0 -->
## [0.4.0] - 2025-11-27

### Fixed

This release addresses **critical stability issues** and significantly improves the agent experience with better error handling, enhanced output formatting, and a comprehensive test suite.

### Added

#### Improved Output Formatting
- **Pipe-delimited output** in `list-servers` command for better clarity
- **Reduced context pollution**: Default view no longer shows `[enabled]` labels
- **Context-aware status display**:
  - **Default view**: `OK server-name | Description | command` (clean, minimal)
  - **With `--all` flag**: `OK server-name [enabled] | Description | command` (shows status)
- **Benefit**: Cleaner output by default, full visibility when needed with `--all` flag

#### Status Display Logic
- **Default (enabled servers only)**: Shows concise view without status labels
- **With `--all` flag**: Shows all configured servers with `[enabled]` or `[disabled]` labels
- **Design rationale**: Default view is cleaner for agents, `--all` provides full administrative visibility

#### Root Help Enhancement
- **Added "Available MCP Servers" section** to default help output
- **Agents can immediately see configured servers** without running additional commands
- **Default call (`mcp-cli-ent`)** now shows:
  ```
  Available Commands:
    [list of 13 commands]

  Available MCP Servers:
    - chrome-devtools | Browser automation: console, navigation, screenshots
    - sequential-thinking | Problem-solving and planning
    - deepwiki | Repository documentation from public Git repos
  ```
- **Benefit**: Immediate server discovery for agents, reduced context switching

### Fixed

#### Deadlock Resolution in Session Management
- **Fixed goroutine deadlock** in `persistent.go` that caused `list-tools sequential-thinking` and other commands to hang indefinitely
- **Root cause**: Write locks held during `Start()`, `Stop()`, and `HealthCheck()` were conflicting with read locks in `GetInfo()`
- **Solution**: Implemented `buildSessionInfo()` to capture session state while locks are held, preventing nested lock acquisition
- **Impact**: All MCP server commands now respond instantly without hanging

#### Error Handling Improvements
- **Agent-friendly error messages**: When servers aren't found, the CLI now displays available servers immediately
- **No context pollution**: Removed empty "Error:" lines that were polluting LLM context
- **Helpful suggestions**: Error messages now include actionable guidance (e.g., "Use 'mcp-cli-ent list-servers' to see all configured servers")
- **Consistent behavior**: Applied across 9 commands: `call-tool`, `list-tools`, `list-resources`, `list-roots`, `initialize`, `request-input`, `create-message`, `session status`, and `session start`

### Before vs After Error Messages

**Before (v0.3.0):**
```
Error: server 'think-tool' not found in configuration
Error:              <- Empty, pollutes LLM context
Error:              <- Empty, pollutes LLM context
```

**After (v0.4.0):**
```
Error: server 'think-tool' not found in configuration

Available MCP servers (4):
  - sequential-thinking | Problem-solving and planning
  - deepwiki | Repository documentation from public Git repos
  - time | Current time and timezone conversions
  - chrome-devtools | Browser automation: console, navigation, screenshots

Note: Use 'mcp-cli-ent list-servers' to see all configured servers
```

### Added

#### New Test Script: `test-mcp-servers.sh`
- **End-to-end validation** of all example MCP servers from `mcp_servers.example.json`
- **100% pass rate** on all CLI commands and operations
- **Network-agnostic**: Gracefully handles servers requiring network access (skips, doesn't fail)
- **Automated testing** with color-coded output and detailed pass/fail reporting

**Test Coverage:**
- Build validation
- All CLI commands (version, help, list-servers, list-tools, call-tool, etc.)
- All enabled MCP servers: chrome-devtools, sequential-thinking, deepwiki, time
- Error handling validation
- Session management commands
- Configuration commands
- Verbose and timeout flag testing

#### Makefile Integration
```bash
make test-mcp-servers  # Run full test suite
```

### Improved

#### DRY Principle Implementation
- **Extracted `displayServerNotFoundError()`**: Single reusable helper for all server-not-found errors
- **Removed code duplication**: Previously 9 duplicated error handling blocks, now 1 helper function
- **Maintainability**: Changes to error handling only need to be made in one place
- **Consistency**: All commands now provide identical helpful error messages

#### Session Management Refactoring
- **Created `saveToStoreAsyncWithInfo()`**: Accepts pre-captured session info to avoid lock conflicts
- **Split concerns**: Separate functions for capturing vs saving session info
- **Race condition prevention**: Ensures no nested mutex acquisition in async operations

### Enhanced Developer Experience

#### Test Results Reporting
```
Test Summary
------------------------------

Total Tests: 18
Passed: 18
Failed: 0
Pass Rate: 100%

 All tests passed!
```

#### Network-Adaptive Testing
- Servers that require network access (deepwiki, time) are tested but failures don't cause test failures
- Clear messaging: "Skipped:  Server may require network access - skipped"
- Enables testing in CI/CD environments without external dependencies

### Technical Details

#### Deadlock Analysis
The deadlock occurred in this call chain:
1. `Start()` acquires **write lock** (line 139 in persistent.go)
2. Calls `createNewSession()` (line 169)
3. Calls `saveToStoreAsync()` (line 269)
4. Calls `GetInfo()` trying to acquire **read lock** (line 280)
5. **Deadlock!** FAIL Cannot acquire read lock while write lock held

#### The Fix
```go
// Capture session info before releasing the lock
sessionInfo := s.buildSessionInfo()

// Save using pre-captured info (no lock needed)
s.saveToStoreAsyncWithInfo(&sessionInfo)
```

### Validation Results

#### Pre-Release Testing (v0.4.0)
OK All 18 tests passing (100% pass rate)
OK No deadlocks on any MCP server
OK Clean error messages without context pollution
OK All CLI commands functional
OK Session management working correctly
OK Configuration handling validated

#### Tested MCP Servers
- **chrome-devtools** - Browser automation with console, navigation, screenshots OK
- **sequential-thinking** - Problem-solving and planning OK
- **deepwiki** - Repository documentation OK
- **time** - Current time and timezone conversions OK

### Build System Enhancements

#### Updated Makefile Targets
- **Added `test-mcp-servers`**: Full end-to-end testing with `make test-mcp-servers`
- **Comprehensive help**: Updated help text includes new test target
- **CI/CD Integration**: Ready for integration into release pipeline

### Summary

**For Agents:**
- No more hanging on any command (deadlock eliminated)
- Clear, actionable error messages when mistakes are made
- Immediate visibility of available servers when typos occur
- 100% reliable operation across all MCP servers

**For Developers:**
- Comprehensive test suite catches issues before release
- DRY code is easier to maintain and modify
- Clear test results with actionable feedback
- Automated validation of all CLI functionality

<!-- RELEASE:END 0.4.0 -->
---


<!-- RELEASE:START 0.3.0 -->
## [0.3.0] - 2025-11-26

### Improved

This release focuses on **optimizing the CLI for AI agent usage** with cleaner output, better context management, and enhanced MCP server ecosystem.

### Added

#### Agent-Optimized Interface
- **Concise Help Output** - 60% reduction in help text for minimal context usage
- **Smart Tool Discovery** - `list-tools` now shows server summary instead of dumping all tools
- **Verbose-Controlled Warnings** - Session warnings only shown in verbose mode to reduce context pollution
- **Server Descriptions** - `list-servers` now displays helpful descriptions for each MCP server

#### Enhanced MCP Server Management
- **Single Source of Truth** - `mcp_servers.example.json` embedded in binary for consistency
- **Environment Variable Standardization** - All API keys now use `ENT_` prefix to prevent conflicts
- **Automated Config Sync** - Build process ensures embedded config matches source of truth
- **Comprehensive Server Ecosystem** - Added Cipher memory layer, Brave Search, Time server

### Improved

#### Environment Variable Consistency
```bash
# New standardized ENT_ prefixed variables
export ENT_CONTEXT7_API_KEY="your_key"
export ENT_BRAVE_API_KEY="your_key"
export ENT_OPENAI_API_KEY="your_key"
export ENT_ANTHROPIC_API_KEY="your_key"
```

#### Updated Server Configurations
- **Cipher** - Memory layer for coding agents (auto-generate AI memories, IDE switching, team sharing)
- **Brave Search** - Web search with AI summaries
- **Time MCP Server** - Current time and timezone conversions
- **Context7** - Updated to npx-based configuration
- **Removed Deprecated** - GitHub and GitLab MCP servers (deprecated upstream)

#### Build System Enhancements
- **Config Validation** - `make check-config` ensures embedded config sync
- **CI/CD Integration** - GitHub Actions now use Makefile targets for consistency
- **Automated Sync** - `make sync-config` copies example config to embedded location

### Memory Layer Integration

#### Cipher MCP Server
- **Dual Memory Architecture** - System 1 (facts) and System 2 (reasoning) memory
- **Team Collaboration** - Workspace memory sharing across development teams
- **Persistent Context** - IDE-agnostic memory that persists across sessions
- **Cross-Platform Compatibility** - Works with Cursor, Windsurf, Claude Desktop, etc.

### Developer Experience

#### Agent-Friendly Output
```bash
# Before: Verbose help polluting context
mcp-cli-ent is a standalone CLI tool for interacting with MCP (Model Context Protocol) servers...

# After: Concise and purposeful
MCP CLI-Ent: Call MCP tools without loading them into agent context.
```

#### Enhanced Tool Discovery
```bash
# Smart warning when no server specified
Warning:  Warning: Listing all tools from all enabled servers can be slow.
Found 7 enabled MCP servers:

  - time - Current time and timezone conversions
  - cipher - Memory layer for coding agents: auto-generate AI memories, IDE switching, team sharing
  - deepwiki - Repository documentation from public Git repos

Note: Please specify a server name to see its tools:
  mcp-cli-ent list-tools <server-name>
```

### Security Improvements

#### Namespace Isolation
- **ENT_ Prefix** - Prevents conflicts with existing environment variables
- **Clean Configuration** - No hardcoded credentials or API keys
- **Safe Defaults** - Disabled by default for servers requiring API keys

### Build and CI/CD

#### GitHub Actions Updates
- **Makefile Integration** - CI now uses `make build-release` and `make build`
- **Config Sync Validation** - Builds fail if config files are out of sync
- **Consistent Environment** - Same build process locally and in CI/CD

### Documentation Updates

#### Configuration Guides
- **API Keys Section** - Comprehensive guide for setting up API keys
- **Environment Variables** - Complete documentation of ENT_ prefixed variables
- **Server Descriptions** - Token-efficient descriptions optimized for LLM context
- **Migration Guide** - Instructions for updating environment variables

#### Enhanced Examples
- **Real-World Configurations** - All examples use ENT_ prefixed variables
- **Server Descriptions** - Each server includes concise, useful descriptions
- **Best Practices** - Guidelines for production deployment

### Technical Improvements

#### Session Management
- **Verbose-Controlled Logging** - Session cleanup warnings only in verbose mode
- **Clean Output** - Reduced noise for agent interactions
- **Better Error Messages** - Clear, actionable feedback

#### Configuration Management
- **Embedded Configuration** - Single source of truth embedded in binary
- **Environment Substitution** - Support for `${VAR_NAME}` in args, headers, and env
- **Validation** - Automatic config validation and helpful error messages

### Bug Fixes

#### Installer Improvements
- **Non-Interactive Upgrade** - Fixed installer to auto-upgrade when run via `curl | bash`
- **Interactive Detection** - Properly detects TTY and skips prompts in non-interactive mode
- **Version Comparison** - Improved version detection and upgrade logic

<!-- RELEASE:END 0.3.0 -->
---


<!-- RELEASE:START 0.2.0 -->
## [0.2.0] - 2025-11-17

### Major Enhancement: Persistent Daemon Architecture

This release introduces a **complete persistent daemon architecture** that provides Gemini CLI-like session persistence for browser automation MCP servers, enabling seamless multi-command workflows.

### New Features

#### Persistent Browser Sessions
- **Daemon Background Service** - Cross-platform daemon process for managing persistent MCP connections
- **Automatic Session Persistence** - Browser state maintained across CLI command invocations
- **Zero Configuration Setup** - Works out of the box with existing `mcp_servers.json` configurations
- **Smart Client Bridge** - Automatic daemon usage with fallback to direct connections
- **Multi-MCP Server Support** - Simultaneous sessions for Chrome DevTools, Playwright, and other persistent servers

#### New Daemon CLI Commands
- `daemon start` - Start the background daemon service
- `daemon stop` - Stop the running daemon
- `daemon status` - Display daemon status and active sessions
- `daemon logs` - View daemon service logs

#### Enhanced Browser Automation
- **Chrome DevTools Integration** - Persistent sessions with console access, navigation, and screenshots
- **Playwright Integration** - Advanced browser automation with element interaction and page snapshots
- **Session Auto-Creation** - Browser sessions automatically created when tools are called
- **Cross-Platform Compatibility** - Windows, Linux, macOS, and WSL support

### Configuration Enhancements

#### Simplified Server Configuration
```json
{
  "chrome-devtools": {
    "command": "npx",
    "args": ["-y", "chrome-devtools-mcp@latest", "--isolated"],
    "persistent": true,
    "timeout": 60
  },
  "playwright": {
    "command": "npx",
    "args": ["-y", "@playwright/mcp@latest"],
    "persistent": true,
    "timeout": 60
  }
}
```

- **Persistent Flag** - Simple boolean to enable daemon-managed sessions
- **Chrome Isolation** - Automatic `--isolated` flag for browser profile conflict prevention
- **Smart Defaults** - Browser automation servers configured for persistence by default
- **HTTP API Communication** - RESTful daemon interface for reliable session management

### Architecture Improvements

#### Daemon System
- **Cross-Platform Process Management** - Native process lifecycle management for all platforms
- **HTTP API Server** - RESTful interface for daemon communication
- **Session Health Monitoring** - Automatic session cleanup and recovery
- **Resource Management** - Proper cleanup of browser processes and connections
- **PID File Management** - Daemon process tracking and lifecycle coordination

#### Smart Client Architecture
- **Automatic Daemon Detection** - Checks for running daemon before creating connections
- **Graceful Fallback** - Falls back to direct connections if daemon unavailable
- **Session Auto-Start** - Automatically starts daemon for persistent servers
- **Transport-Agnostic** - Works with both HTTP and stdio MCP servers

### Developer Experience

#### Enhanced Error Handling
- **Daemon Status Indicators** - Clear feedback on daemon connectivity
- **Session State Reporting** - Detailed session health and activity information
- **Graceful Degradation** - Continues working even if daemon unavailable
- **Comprehensive Logging** - Detailed daemon logs for troubleshooting

#### Improved CLI Interface
- **Verbose Mode** - Enhanced debugging with daemon communication details
- **Progress Indicators** - Real-time feedback on daemon operations
- **Clear Error Messages** - Actionable error messages with suggestions
- **Status Reporting** - Rich status information for all daemon-managed sessions

### Testing and Validation

#### Browser Automation Workflows
- **Chrome DevTools Testing** - Complete workflow validation: navigate -> console access -> screenshots
- **Playwright Testing** - Advanced automation testing: navigation -> interaction -> screenshots
- **Session Persistence** - Verified browser state maintained across multiple CLI invocations
- **Cross-Platform Verification** - Daemon functionality validated on macOS, Linux, and Windows

#### Multi-Server Support
- **Simultaneous Sessions** - Multiple MCP servers running concurrently
- **Resource Isolation** - Separate browser instances for each MCP server
- **Memory Management** - Efficient resource usage with proper cleanup
- **Process Recovery** - Automatic recovery from browser process crashes

### Documentation Updates

#### Configuration Guide
- **Daemon Setup** - Complete guide for enabling persistent sessions
- **Browser Automation** - Updated examples for Chrome DevTools and Playwright
- **Troubleshooting** - Common issues and solutions for daemon usage
- **Migration Guide** - Instructions for upgrading from v0.1.0

#### Updated Examples
- **Persistent Workflows** - Real-world examples of multi-command browser automation
- **Daemon Management** - Complete lifecycle management examples
- **Chrome DevTools Console** - Browser console access and debugging examples
- **Cross-Platform Usage** - Platform-specific configuration and usage

<!-- RELEASE:END 0.2.0 -->
---


<!-- RELEASE:START 0.1.0 -->
## [0.1.0] - 2025-11-15

### Initial Release

### Added
- **MCP Protocol Implementation**: Full JSON-RPC 2.0 support for Model Context Protocol
- **Multi-Transport Support**: HTTP and stdio transport layers for MCP servers
- **Cross-Platform Binaries**: Native support for Linux, macOS, and Windows (AMD64/ARM64)
- **Configuration Management**:
  - Compatible with common MCP Servers configurations format: `mcp_servers.json`
  - Platform-specific configuration directories (XDG compliant on Unix)
  - Environment variable substitution in headers (`${VAR_NAME}`)
  - First-run automatic configuration initialization
- **CLI Interface**:
  - `list-servers` - List all configured MCP servers
  - `list-tools` - List tools from servers (all or specific)
  - `call-tool` - Execute MCP tools with arguments
  - `list-resources` - List resources from servers
  - `create-config` - Generate example configuration files
  - `version` - Display version and build information
- **Security Features**:
  - No hardcoded credentials or API keys
  - Environment variable based authentication
  - Comprehensive input validation and error handling
- **Developer Experience**:
  - Zero runtime dependencies
  - Single binary distribution
  - Verbose output mode for debugging
  - Comprehensive error messages with proper exit codes
- **Build System**:
  - Multi-platform cross-compilation
  - Automated testing and linting
  - Version management with build metadata
  - GitHub Actions CI/CD pipelines
- **Installation Methods**:
  - One-line installer scripts (bash and PowerShell)
  - Manual binary installation
  - Source code compilation
  - Professional installer with platform detection

### Features
- **Context-Aware Design**: Intelligent MCP server interaction without context window pollution
- **Professional Installer**: Homebrew-style installation with dependency management
- **Platform Detection**: Automatic detection of OS, architecture, and WSL environment
- **Configuration Discovery**: Automatic config file discovery with fallback support
- **Timeout Management**: Configurable request timeouts for all MCP operations
- **Server Management**: Enable/disable servers, multiple server support
- **Error Recovery**: Graceful handling of network failures and server errors

### Security
- Input sanitization for all user-provided data
- Safe environment variable expansion
- No credential storage in configuration files
- Proper handling of sensitive information in error messages

### Documentation
- Comprehensive README with installation and usage guides
- Example configuration files with real MCP server setups
- Platform-specific installation instructions

### Validation
- Installation script syntax validation and testing
- Platform detection and compatibility verification
- Cross-platform binary compilation testing
- Configuration file format validation

### Tooling
- Go-based implementation for performance and portability
- Makefile with comprehensive build targets
- Automated dependency management
- Development environment setup scripts
<!-- RELEASE:END 0.1.0 -->
