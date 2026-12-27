# Developer commands for the portal (root project, excluding app1/).
# `make check` is the merge gate and runs the same scripts as CI.

# Statement-coverage floor in percent. The project starts at 20%.
# Raise it as tests cover more code.
COVERAGE ?= 20

# ./check.sh installs golangci-lint into GOPATH/bin.
export PATH := $(shell go env GOPATH)/bin:$(PATH)

.PHONY: fix check lint test vuln

# Auto-fix while you work.
fix:
	golangci-lint run --fix
	golangci-lint fmt
	go mod tidy
	npm run check:fix

# Full gate: checks, tests and coverage, then security scans.
check:
	./check.sh
	./security.sh

lint:
	golangci-lint fmt --diff
	golangci-lint run

# Race tests with a coverage gate. -count=1 defeats the test cache.
# Database setup and test helpers are excluded: migration coverage depends on
# whether RefreshDatabase rebuilds its database copy, so it is not stable.
test:
	go test -race -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
	@awk 'NR == 1 || $$1 !~ /^app\/(database|tests)\//' coverage.out > coverage.filtered
	@go tool cover -func=coverage.filtered | awk -v min=$(COVERAGE) '/^total:/ { sub("%", "", $$3); print "coverage: " $$3 "% (minimum " min "%)"; exit ($$3 + 0 < min) }'

# govulncheck, gosec, npm audit and gitleaks, pinned in security.sh.
vuln:
	./security.sh
