# AGENTS.md

This project follows the architecture playbook
[`iwwwanow/architecture`](https://github.com/iwwwanow/architecture) **v1.12.0**.

## Profiles

| Package | Profile |
|---|---|
| `apps/circle` | `web` |
| `apps/server` | `service` |

A package records only its profile deviations (rule ID, reason, date, removal condition) in
`apps/<name>/AGENTS.md`. The playbook version lives here, once per repository.

Work projects keep their own conventions — these rules do not apply there.

## Repository conventions

- Conventional Commits; semantic-release creates tags and GitHub Releases on `master`.
- Exact version pins everywhere: no `^`, `~` or `latest`.
- Database: SQLite (`modernc.org/sqlite`) for the first deploy, behind repository ports; moving to
  Postgres is tracked in the backlog.
