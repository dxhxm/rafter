# Rafter

API-first release readiness and deployment validation tool.

## Run locally
    make run
    curl -i http://localhost:8080/health

## Test
    make test

## API

| Method | Path | Purpose |
|---|---|---|
| GET | /health | Liveness |
| POST | /api/v1/releases | Submit and evaluate a release (201 even when the decision is FAIL) |
| GET | /api/v1/releases | Recent releases, newest first (`?limit=1..100`) |
| GET | /api/v1/releases/{id} | One release (404 if unknown) |
| GET | /api/v1/policies | The policy being enforced |

Policy lives in `policies/default.yaml`. Data is stored in SQLite at `DATABASE_PATH`.

## Smoke test
Start the server with `make run`, then in another terminal run `make smoke`.
