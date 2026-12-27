# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Auto-fix formatting and lint findings: `make fix`
- Run tests with coverage: `make test` (race tests and a statement-coverage floor, default 20%, excluding database setup and test helpers; set `COVERAGE=...` to change it, e.g. `make test COVERAGE=60`)
- Run one test: `go test -race ./tests/feature -run TestName`
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `golangci-lint fmt`
- Lint Go: `golangci-lint run`
- Run everything before you finish: `make check` (runs `./check.sh` then `./security.sh`; `./check.sh` alone is the fast gate without the network security scans)
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Go rules

- Layout stays Laravel Go: `main.go`, `bootstrap/app.go`, `routes/`, `handlers/<feature>/`, `models/`, `services/`, `jobs/`, `listeners/`, `commands/`, `database/`, `tests/feature/`. Handlers are the HTTP layer, models are the store, and services hold shared logic. Do not add `cmd/` or `internal/`.
- Pass `context.Context` as the first argument in models, services, commands, jobs, listeners, and seeders. Route handlers keep the framework signature `(r *web.Request) *web.Response`; `*web.Request` is the context, so pass `r` on as the context.
- Return errors. Wrap them with what failed: `fmt.Errorf("create user: %w", err)`. Check wrapped errors with `errors.Is` and `errors.As`.
- Pass dependencies through `New...` constructors or through `services.New` / `services.From(ctx)`. Define an interface in the package that uses it, and only when there is a real need.
- Return early. Do not write `else` after a `return`.
- Read request input through `r.Validate`, `r.Query`, and `r.JSON`. When you decode JSON with `encoding/json` directly, call `DisallowUnknownFields` on the decoder.
- Write table-driven tests for pure logic and HTTP feature tests for routes (`tests.New(t)`). Test files are exempt from the `funlen` and `cyclop` limits.
- Do not edit `.golangci.yml` to silence an error. If a finding is wrong, add `//nolint:<linter> // reason` on that line and give the reason.
- Before you finish, run `make fix` and `make check`. `./check.sh` runs frontend check and build, Go format, lint, build, vet, and race tests with the coverage gate. `./security.sh` runs govulncheck, gosec, npm audit, and gitleaks.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
