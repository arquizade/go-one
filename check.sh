#!/usr/bin/env bash
#
# One-command verification for the portal (root project, excluding app1/).
#
# Order matters: the frontend builds public/build, and the Go tests render the
# Inertia root view against it. Pipefail is on, so a failure inside a pipe also
# fails the script.
#
#   ./check.sh
#
set -euo pipefail

cd "$(dirname "$0")"
export PATH="$(go env GOPATH)/bin:$PATH"

# Pinned so CI and laptops report the same findings.
GOLANGCI_LINT_VERSION="v2.16.0"

# Statement-coverage floor in percent. The project starts at 20%.
COVERAGE="${COVERAGE:-20}"

if [ -t 1 ]; then
  bold=$'\033[1m'
  red=$'\033[31m'
  green=$'\033[32m'
  reset=$'\033[0m'
else
  bold=""
  red=""
  green=""
  reset=""
fi

step() { printf '\n%s▸ %s%s\n' "$bold" "$1" "$reset"; }
ok() { printf '%s  ✓ %s%s\n' "$green" "$1" "$reset"; }
die() {
  printf '%s  ✗ %s%s\n' "$red" "$1" "$reset" >&2
  exit 1
}

started=$SECONDS

command -v npm >/dev/null 2>&1 || die "npm not found"
command -v go >/dev/null 2>&1 || die "go not found"

# ---- frontend --------------------------------------------------------------

if [ ! -x node_modules/.bin/vp ]; then
  step "frontend: install dependencies (npm ci)"
  npm ci
fi

step "frontend: format, lint, type-check (vp check)"
npm run check

step "frontend: production build into public/build (vp build)"
npm run build

# ---- Go --------------------------------------------------------------------

step "go: install golangci-lint (${GOLANGCI_LINT_VERSION})"
command -v golangci-lint >/dev/null 2>&1 || go install "github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION}"
ok "golangci-lint available"

step "go: format (golangci-lint fmt)"
fmt_diff="$(golangci-lint fmt --diff)"
if [ -n "$fmt_diff" ]; then
  printf '%s\n' "$fmt_diff" >&2
  die "unformatted files (fix with: golangci-lint fmt)"
fi
ok "gofumpt and gci clean"

step "go: lint (golangci-lint run)"
golangci-lint run
ok "lint clean"

step "go: build"
go build ./...

step "go: vet"
go vet ./...

step "go: tests (race detector, coverage >= ${COVERAGE}%)"
# -count=1 defeats the test cache: a green gate should mean the tests ran.
# -coverpkg=./... counts the portal code that the HTTP feature tests call.
go test -race -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
# Database setup and test helpers are excluded: migration coverage depends on
# whether RefreshDatabase rebuilds its database copy, so it is not stable.
awk 'NR == 1 || $1 !~ /^app\/(database|tests)\//' coverage.out > coverage.filtered
if ! go tool cover -func=coverage.filtered | awk -v min="$COVERAGE" '/^total:/ { sub("%", "", $3); printf "  coverage: %s%% (minimum %s%%)\n", $3, min; exit ($3 + 0 < min) }'; then
  die "coverage below ${COVERAGE}%"
fi
ok "tests pass; coverage >= ${COVERAGE}%"

printf '\n%s✓ all checks passed in %ss%s\n' "$green" "$((SECONDS - started))" "$reset"
