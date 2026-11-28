# Rafter

![CI](https://github.com/dxhxm/rafter/actions/workflows/ci.yaml/badge.svg)
![Release Check](https://github.com/dxhxm/rafter/actions/workflows/release-check.yaml/badge.svg)

API-first release readiness and deployment validation tool written in Go. CI pipelines submit check results, Rafter evaluates them against a strict YAML policy (`PASS` / `WARN` / `FAIL`), and persists every decision in SQLite for audit.

## Architecture

```mermaid
flowchart LR
    CI[GitHub Actions<br/>ci.yaml & release-check.yaml] -->|Check results JSON| GW[WSO2 API Platform<br/>Self-Hosted Gateway]
    GW -->|API-Key + Rate Limit| API[Rafter REST API<br/>Go on kind Kubernetes]
    API --> POLICY[Policy Engine<br/>policies/default.yaml]
    POLICY --> DB[(SQLite PVC<br/>/data/rafter.db)]
    CI -->|Immutable SHA image| ECR[(AWS ECR<br/>Managed by Terraform)]
```

## Run locally
```bash
make run
curl -i http://localhost:8080/health
```

## Test
```bash
make test
make test-race
```

## API

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/health` | Liveness and readiness health check |
| `POST` | `/api/v1/releases` | Submit and evaluate a release (returns HTTP `201` even when `decision` is `FAIL`) |
| `GET` | `/api/v1/releases` | Recent releases, newest first (`?limit=1..100`) |
| `GET` | `/api/v1/releases/{id}` | Retrieve a single release record (`404` if unknown) |
| `GET` | `/api/v1/policies` | Retrieve the active policy being enforced |

Policy lives in `policies/default.yaml` (fail-closed: any missing, failed, or skipped required check returns `FAIL`). Data is stored in SQLite at `DATABASE_PATH`.

### Example request
```bash
curl -i -X POST http://localhost:8080/api/v1/releases \
  -H "Content-Type: application/json" \
  -d '{
    "repository": "dxhxm/rafter",
    "commit_sha": "0123456789abcdef0123456789abcdef01234567",
    "checks": [
      {"name": "unit-tests", "status": "passed", "required": true},
      {"name": "terraform-validation", "status": "passed", "required": true}
    ]
  }'
```

## Smoke test
Start the server with `make run`, then in another terminal run `make smoke`.

## API contract
The OpenAPI 3.0.3 definition is in [`api/openapi.yaml`](api/openapi.yaml).
A test (`internal/api/openapi_test.go`) checks that the documented operations are served and the enums match the Go code.

## Docker
```bash
make docker-build
make docker-run          # data persists in the "rafter-data" volume
make smoke               # in another terminal
```

The image is a static Go binary (`CGO_ENABLED=0`) on `gcr.io/distroless/static-debian12:nonroot`, running as UID `65532`. SQLite data is stored in `/data`; mount a volume there or history is lost when the container is removed.

## CI & Release Gate
- **`.github/workflows/ci.yaml`**: runs on every push to `main` and every pull request — `gofmt`, `go mod tidy`, `go vet`, `go test -race`, Docker build + smoke test, and (on `main`) idempotent push to AWS ECR tagged by commit SHA.
- **`.github/workflows/release-check.yaml`**: runs `unit-tests` (`go test -race`) and `terraform-validation` (`terraform fmt -check` + `terraform validate`), submits evidence to Rafter via [`scripts/release-gate.sh`](scripts/release-gate.sh), and only unlocks the downstream `deploy` job when Rafter returns `PASS` (or `WARN`). Includes a manual `workflow_dispatch` `simulate_failure` input to verify that a `FAIL` decision blocks deployment.

## Infrastructure (Terraform)
The ECR repository is managed with Terraform in `terraform/environments/dev`, using the reusable module in `terraform/modules/ecr`.

```bash
cp terraform/environments/dev/terraform.tfvars.example terraform/environments/dev/terraform.tfvars
export AWS_ACCESS_KEY_ID="..."
export AWS_SECRET_ACCESS_KEY="..."
make tf-init
make tf-validate
make tf-plan
make tf-apply
make tf-destroy        # remove everything this configuration created
```

Credentials come from an IAM user's access key, set as environment variables. State files, plan files, and `terraform.tfvars` are gitignored and must never be committed. Commit `.terraform.lock.hcl`.

### A note on CI authentication
GitHub Actions authenticates to AWS with a scoped IAM user access key (`rafter-ci`, limited to push/pull on the `rafter` ECR repository), stored as encrypted GitHub secrets. The project also includes a complete, working Terraform module for GitHub OIDC federation (`terraform/modules/github-oidc`), which is the preferred keyless approach — it is not deployed here because this AWS account is a member account inside an organization whose Service Control Policy explicitly denies `iam:CreateOpenIDConnectProvider`. On an unrestricted AWS account, swap the access-key step in `ci.yaml` for the OIDC `role-to-assume` step and apply that module instead.

### Image publishing
On every push to `main`, CI builds the image (`--provenance=false --sbom=false`), smoke-tests it, then pushes it to ECR tagged with the commit SHA. Because the repository uses immutable tags, re-running a workflow for an already-pushed commit is detected and the push step is skipped rather than failing. Pull requests never authenticate to AWS.

## Local Kubernetes
```bash
kind create cluster --name rafter
make docker-build
kind load docker-image rafter:local --name rafter
make k8s-apply
make k8s-status
make k8s-port-forward    # forwards service/rafter to localhost:8081
```

No remote registry is needed: `kind load docker-image` loads the image directly into the local cluster's container runtime (`imagePullPolicy: Never`).

### Configuration, persistence & resilience
- **ConfigMap** (`deployments/kubernetes/configmap.yaml`): supplies environment variables and mounts `policies/default.yaml` read-only into `/etc/rafter/policy`. Editing the ConfigMap requires `kubectl rollout restart deployment/rafter -n rafter` to take effect.
- **PersistentVolumeClaim** (`deployments/kubernetes/pvc.yaml`): provides 256Mi `ReadWriteOnce` storage mounted at `/data` so SQLite history survives pod deletion and restarts.
- **Probes & resource limits** (`deployments/kubernetes/deployment.yaml`): configured with `startupProbe`, `readinessProbe`, and `livenessProbe` on `/health`, plus CPU (`50m`/`250m`) and memory (`32Mi`/`128Mi`) requests and limits.

## API Gateway (WSO2 API Platform)
Rafter's Go backend intentionally leaves authentication and rate limiting to an API gateway. The project was integrated with the **WSO2 API Platform** (hosted control plane + local Self-Hosted Gateway `v1.2.0`) with **API Key Auth** (`API-Key` header) and **Rate Limit - Advanced** (`5 req/min`), verified across unauthorized (`401`), authorized (`200`), release evaluation (`201 PASS`), and rate-limited (`429`) calls.

See [`docs/gateway-notes.md`](docs/gateway-notes.md) for the full architecture, configuration, and verification log.

## Teardown & Cost Control
When you finish working with local clusters, containers, or AWS resources:

```bash
# Remove Rafter Kubernetes manifests (keeps kind cluster)
make k8s-clean

# Delete the local kind cluster completely
kind delete cluster --name rafter

# Stop the local WSO2 Self-Hosted Gateway (run inside your gateway directory)
docker compose down

# Destroy Terraform-managed AWS ECR resources to avoid ongoing storage charges
make tf-destroy
```
