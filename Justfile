default:
    @just --list

# Build development binary to bin/mcp-cli-ent
build:
    make build

# Build optimized release binary
build-release:
    make build-release

# Format Go code
fmt:
    make fmt

# Run go vet
vet:
    make vet

# Run unit tests
test:
    make test

# Run full checks (config, fmt, vet, lint, test, build)
check:
    make check

# Local CI verification gate
ci: check

# Cross-build all release binaries into dist/ (uses Makefile release targets)
release-build:
    ./scripts/build-release.sh

# Sign darwin release binaries in dist/ (Developer ID; DIST_DIR=... just release-sign)
release-sign:
    ./scripts/sign-release.sh

# Notarize the universal zip and regenerate checksums (DIST_DIR=... just notarize-release)
notarize-release:
    ./scripts/notarize-release.sh

# Full local darwin release pipeline: cross-build, sign, notarize
release-darwin: release-build release-sign notarize-release
