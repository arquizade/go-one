#!/usr/bin/env bash
#
# One-command verification for the portal (root project, excluding app1/).
#
# Order matters: the frontend builds public/build, and the Go tests render the
# Inertia root view against it. Every step runs without a pipe so the script
# exits with the status of the command that actually failed.
#
#   ./check.sh
#
set -euo pipefail

cd "$(dirname "$0")"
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

step "go: gofmt"
unformatted="$(find . \( -path ./app1 -o -path ./node_modules -o -path ./vendor -o -path ./.git \) -prune -o -name '*.go' -exec gofmt -l {} +)"
if [ -n "$unformatted" ]; then
  printf '%s\n' "$unformatted" >&2
  die "unformatted files (fix with: gofmt -w <file>)"
fi
ok "gofmt clean"

step "go: build"
go build ./...

step "go: vet"
go vet ./...

step "go: tests"
# -count=1 defeats the test cache: a green gate should mean the tests ran.
go test -count=1 ./...

printf '\n%s✓ all checks passed in %ss%s\n' "$green" "$((SECONDS - started))" "$reset"
