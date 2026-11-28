# WSO2 API Platform Gateway Integration Notes

Notes from integrating **Rafter** with the **WSO2 API Platform** (hosted control plane at `https://console.bijira.dev/` + local Self-Hosted Gateway `v1.2.0`).

## Architecture

```text
Client (curl / CI)
  │  HTTPS (:8443) + API-Key header
  ▼
Self-Hosted Gateway (local-gateway, Docker v1.2.0)
  │  Outbound registration to console.bijira.dev (via git-ignored configs/keys.env)
  │  Routes traffic to http://host.docker.internal:8081
  ▼
Rafter Go API (kind Kubernetes cluster, namespace: rafter, port-forwarded 8081:8080)
  │
  ▼
SQLite PVC (/data/rafter.db)
```

### Why a Self-Hosted Gateway?
- The hosted WSO2 API Platform console runs in the cloud and cannot reach `localhost` or a private `kind` Kubernetes cluster.
- Running the **Self-Hosted Gateway** locally in Docker solves this: it connects *outward* to the cloud control plane (`console.bijira.dev`) to receive API configurations and policies, while forwarding runtime traffic to Rafter on the Mac via `http://host.docker.internal:8081`.
- Port `8081` is used for `kubectl port-forward -n rafter service/rafter 8081:8080` to avoid conflicting with the gateway's own host port `8080`.

## Configuration Summary

- **Organization:** `dahamdev`
- **Gateway:** `local-gateway` (`wso2apip-api-gateway-1.2.0`, Docker Compose with `--env-file configs/keys.env` stored outside this repository)
- **API Proxy:** `Rafter API` (`v1.0`), imported from [`api/openapi.yaml`](../api/openapi.yaml)
- **Gateway Base URL (local HTTPS):** `https://localhost:8443/default/rafter-api/v1.0`
- **Target Backend URL:** `http://host.docker.internal:8081`
- **Attached Policies:**
  - **API Key Auth:** reads key from HTTP header `API-Key` (`in: header`). Chosen over external OAuth2/JWT because it is lightweight and well-suited for CI/CD release-gate pipelines.
  - **Rate Limit - Advanced (`rafter-limit`):** `limit: 5`, `burst: 5`, `duration: 1m` per route.
- **Debugging note:** Initial deployment failed with a gateway-controller validation error (`spec.policies[0].params.quotas.0.limits.0.burst: Must be greater than or equal to 1`). Setting `burst: 5` resolved it and all 5 routes deployed cleanly.

## Verification Results (2026-11-28)

All 4 verification tests passed against `https://localhost:8443/default/rafter-api/v1.0` (with `-k` for the local self-signed TLS certificate; no credentials stored in this file):

| Test | Request | Expected | Actual Result | What It Proved |
| :--- | :--- | :--- | :--- | :--- |
| **1. Unauthorized access** | `GET /health` (no `API-Key` header) | `401 Unauthorized` | `401 Unauthorized` | `API Key Auth` blocks unauthenticated callers before reaching Rafter. |
| **2. Authorized health check** | `GET /health` with `API-Key` header | `200 OK` | `HTTP/2 200` — `{"status":"ok","service":"rafter","version":"dev"}` | Gateway validates the key and reaches Rafter via `host.docker.internal:8081`. |
| **3. Release evaluation** | `POST /api/v1/releases` with passing required checks | `201 Created` + `PASS` | `HTTP/2 201` — `release_id: rel-fb6f95cd98d3`, `decision: PASS`, `policy_version: default-v1` | Full end-to-end release evaluation and SQLite persistence works through the gateway. |
| **4. Rate limiting** | 8 rapid `GET /health` requests | `200` up to limit, then `429` | Requests 1–5: `HTTP 200`; Requests 6–8: `HTTP 429` (`ratelimit-policy: "rafter-limit";q=5;w=60`) | Rate limiting enforces the 5 req/min quota and protects Rafter from overload. |
