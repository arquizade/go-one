# Go One SSO Portal

[![CI](https://github.com/arquizade/go-one/actions/workflows/ci.yml/badge.svg)](https://github.com/arquizade/go-one/actions/workflows/ci.yml)

Go One is a self-hosted single sign-on portal and OpenID Connect (OIDC) identity provider for internal web apps. Users log in once at the portal, then open assigned apps without a new password prompt.

The portal is built with Laravel for Go (beta) and Inertia + React + TypeScript + Tailwind.

> **Status:** Phase 0 proof of concept. Do not use it in production yet. The framework is beta, the OIDC packages are community packages, and some items are still open: key rotation, back-channel logout, MFA, and invites.

## Requirements

- Go 1.27 or later
- Node.js 24 (LTS) and npm
- PostgreSQL 17
- Redis or Valkey 8
- Optional: lerd for local HTTPS, and the Laravel CLI (or use `go run . <command>`)

## Local development

With lerd, the portal runs at https://go-one.test. The checked-in `.lerd.yaml` secures it and starts Postgres and Redis. `docker-compose.yml` provides Postgres 17 and Valkey 8 when you do not use lerd.

### Setup

1. Copy `.env.example` to `.env`. Set `APP_NAME=Go One`, `APP_URL`, `APP_KEY`, `DATABASE_URL`, and `REDIS_URL`. Point `SESSION_DRIVER`, `CACHE_STORE`, and `QUEUE_CONNECTION` at Redis.
2. Set the OIDC settings:
   - `PASSPORT_ISSUER` and `OIDC_ISSUER`: the portal URL (`https://go-one.test` locally). The issuer is fixed and never comes from the request.
   - `PASSPORT_REGISTRATION=false`: this closes public client registration.
   - `PASSPORT_REDIRECT_DOMAINS`: your app origins.
   - Token lifetimes are set in `bootstrap/app.go`: auth code 60 s, ID token 5 min, access token 10 min, refresh token 8 h.
3. Install dependencies and prepare the database:

    ```sh
    npm ci
    laravel migrate
    laravel passport:install
    laravel passport:client --name="My App" --redirect-uri=https://app.example.com/auth/callback --skip-consent
    laravel oidc:client --client=<client-id> --backchannel-logout-uri=https://app.example.com/auth/backchannel-logout --backchannel-logout-session-required
    POC_CLIENT_ID=<client-id> laravel db:seed
    ```

4. Start the portal: `npm run dev`, or `lerd restart` when you use lerd.

The seeder creates a local admin (`admin@example.com`), the Acme tenant, a seeded app and role, and app access. The seed password is in `database/seeders/seeders.go`. It is for local development only.

Apps must never query the portal database.

## Commands

| Command | Purpose |
|---|---|
| `make fix` | Auto-fix Go lint and format findings, tidy modules, fix frontend formatting |
| `make test` | Race tests with a statement-coverage floor (default 20%; set `COVERAGE=60` to change it) |
| `make lint` | Check Go formatting and run golangci-lint |
| `make vuln` | Run govulncheck, gosec, npm audit, and gitleaks (`security.sh`) |
| `make check` | Full merge gate: `./check.sh` then `./security.sh` |
| `./check.sh` | Fast gate: frontend check and build, Go format, lint, build, vet, race tests, and coverage |
| `./security.sh` | Security scans with pinned tool versions |
| `npm run dev` | Run the server, queue worker, and Vite dev server |
| `npm run build` | Build frontend assets |
| `npm run check` / `npm run check:fix` | Check or fix frontend formatting, lint, and types |
| `npm run types:check` | Type-check the frontend |

Run app commands with `laravel <command>` (for example `laravel migrate`, `laravel route:list`), or `go run . <command>` if the Laravel CLI is not installed.

CI (`.github/workflows/ci.yml`) runs `./check.sh` and `./security.sh` on pull requests.

## OIDC endpoints

The portal uses the Authorization Code flow with PKCE (S256). Apps also authenticate with their client secret. Scopes are `openid`, `profile`, and `email` only.

| Method and path | Purpose |
|---|---|
| `GET /.well-known/openid-configuration` | Discovery document |
| `GET /.well-known/jwks.json` | Public signing keys |
| `GET /oauth/authorize` | Start login and authorize |
| `POST /oauth/token` | Issue and refresh tokens |
| `GET`, `POST /oauth/userinfo` | User claims |
| `POST /oauth/revoke` | Revoke tokens |
| `/oauth/logout` | End the session |

The ID token uses RS256 and includes `roles` (only the app's roles in the active tenant) and `tid` (the active tenant id).

## Project layout

- `main.go` and `bootstrap/app.go` — application wiring, middleware, packages, drivers, migrations, seeders, jobs, and listeners.
- `routes/` — web, API, and channel routes.
- `handlers/` — HTTP handlers by feature (`sessions`, `dashboard`, `welcome`).
- `models/` — database models and OIDC claims (`oauth.go`).
- `services/` — shared application services.
- `commands/`, `jobs/`, `listeners/`, `events/` — console commands, queued work, and events.
- `database/` — migrations, seeders, factories, and schema dumps.
- `support/passwords/` — Argon2id hashing.
- `resources/js/pages/` — Inertia React pages.
- `tests/feature/` — feature tests using `tests.New(t)`.
- `AGENTS.md` — repository rules for people and AI agents.
- `SECURITY.md` — how to report a vulnerability and the security scope.

## Security

- Passwords use Argon2id and need 12 or more characters.
- Login is limited to 5 attempts per minute per account and IP.
- Forms use CSRF protection. Login returns the same error for an unknown email and a wrong password.
- The session ID is regenerated after login.
- Tokens stay on app servers and never go in browser storage. Tokens and secrets are never logged.
- `.env`, private keys, and other secrets stay outside the repository. `security.sh` scans for secrets.
- The local seed account and password must never be used outside local development.

Report vulnerabilities as described in [SECURITY.md](SECURITY.md). Do not open a public issue.

## License

Go One is licensed under the MIT License. See [LICENSE.md](LICENSE.md).
