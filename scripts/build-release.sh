#!/usr/bin/env bash
# Cross-build all release binaries into dist/ via the Makefile's release
# targets (version stamping lives in RELEASE_LDFLAGS).
set -euo pipefail
cd "$(dirname "$0")/.."

make release-all
chmod +x dist/mcp-cli-ent-linux-* dist/mcp-cli-ent-darwin-*
