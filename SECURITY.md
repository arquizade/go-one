# Security Policy

## Supported versions

Go One is a pre-1.0 project in Phase 0. There is no stable release yet. Security fixes are made on the `main` branch only.

## Reporting a vulnerability

Do not report security issues in a public issue or pull request.

Use GitHub private vulnerability reporting:

1. Open the [Security tab](https://github.com/arquizade/go-one/security).
2. Click **Report a vulnerability**.

If that button is not available, contact the maintainer [@arquizade](https://github.com/arquizade) through GitHub.

Include:

- A short description of the problem and its impact.
- Steps to reproduce it or a small proof of concept.
- The affected commit or version.
- Any suggested fix.

Do not include real secrets, tokens, personal data, or production data in the report.

## What to expect

- We aim to acknowledge a report within 3 business days.
- We aim to send an initial assessment within 7 days.
- We will agree on a disclosure date with you after a fix is ready. We prefer coordinated disclosure.

## Scope

In scope:

- The portal: OIDC provider endpoints, login and logout, sessions, token issue and refresh, roles and tenant claims, tenant isolation, password hashing, rate limiting, and CSRF protection.
- Secrets in the repository, CI workflows, and security configuration.

Out of scope:

- The local seed credentials in `database/seeders/seeders.go`. They are for local development only.
- Issues that need a modified local host or a leaked local `.env`.
- Automated scanner output with no clear impact.

## Security practices

- Run `make vuln` (or `./security.sh`) before release. It runs govulncheck, gosec, npm audit, and gitleaks with pinned versions.
- Keep secrets out of the repository: `.env`, OAuth keys, and other credentials are ignored by Git and scanned by gitleaks.
- Use HTTPS in production. Keep token lifetimes and other security settings in code review.
