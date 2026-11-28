# Rafter

![CI](https://github.com/dxhxm/rafter/actions/workflows/ci.yaml/badge.svg)
![Release Check](https://github.com/dxhxm/rafter/actions/workflows/release-check.yaml/badge.svg)

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-003B57?style=flat&logo=sqlite&logoColor=white)
![OpenAPI](https://img.shields.io/badge/OpenAPI_3.0.3-6BA539?style=flat&logo=openapiinitiative&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat&logo=docker&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-326CE5?style=flat&logo=kubernetes&logoColor=white)
![Terraform](https://img.shields.io/badge/Terraform-7B42BC?style=flat&logo=terraform&logoColor=white)
![AWS ECR](https://img.shields.io/badge/AWS_ECR-FF9900?style=flat&logoColor=white)
![WSO2 API Platform](https://img.shields.io/badge/WSO2_API_Platform-FF7300?style=flat&logo=wso2&logoColor=white)
![GitHub Actions](https://img.shields.io/badge/GitHub_Actions-2088FF?style=flat&logo=githubactions&logoColor=white)

> **A self-hostable, API-first release readiness gate for CI/CD pipelines.**  
> Collect validation results, enforce consistent release policies, and get a clear, auditable `PASS`, `WARN`, or `FAIL` decision before every deployment.

---

## The Problem It Solves

Modern CI/CD pipelines run dozens of checks — unit tests, Terraform validation, container builds, and security scans — yet release rules are often scattered across ad-hoc shell scripts and inconsistent repository configs. When a deployment is blocked (or slips through), teams lack a single source of truth explaining **what ran**, **which rule failed**, and **why**.

**Rafter** solves this by acting as a central, fail-closed release gate:
1. **Collects** structured check results from your CI/CD pipeline via REST API.
2. **Evaluates** them against a versioned YAML policy (`policies/default.yaml`).
3. **Decides** `PASS`, `WARN`, or `FAIL` with clear, actionable findings (any missing, failed, or skipped required check fails closed).
4. **Audits** every release decision in SQLite so engineers can query historical verdicts anytime.

---

## Architecture

```mermaid
flowchart LR
    DEV[Developer Push / PR] --> CI[GitHub Actions<br/>ci.yaml & release-check.yaml]
    CI -->|Check results JSON| GW[WSO2 API Platform<br/>API Gateway]
    GW -->|API-Key + Rate Limit| API[Rafter REST API<br/>Go + Distroless]
    API --> POLICY[Policy Engine<br/>policies/default.yaml]
    POLICY --> DB[(SQLite<br/>PVC / Local Volume)]
    CI -->|Immutable SHA Image| ECR[(AWS ECR<br/>Managed by Terraform)]
```

### Tech Stack

| Layer | Technology | Role |
|---|---|---|
| **Backend & Policy Engine** | Go (standard library) | REST API, strict JSON validation, fail-closed policy evaluation |
| **Persistence** | SQLite (`modernc.org/sqlite`) | Pure-Go, zero-CGO audit history storage |
| **API Contract** | OpenAPI 3.0.3 (`api/openapi.yaml`) | Contract-tested against Go routes and enums |
| **Containerization** | Docker (multi-stage, distroless) | Static binary running as non-root UID `65532` |
| **Orchestration** | Kubernetes (`kind` + Kustomize) | ConfigMap, PVC persistence, probes, resource limits |
| **Infrastructure as Code** | Terraform + AWS ECR | Modular ECR repository with immutable tags & lifecycle cleanup |
| **API Gateway** | WSO2 API Platform | API Key authentication, rate limiting, Developer Portal |
| **CI/CD** | GitHub Actions | Automated testing, ECR publishing, and Rafter release gating |

---

## Prerequisites

| Tool | Required For | Minimum / Notes |
|---|---|---|
| **Git** | Cloning the repo | Any recent version |
| **Go** | Running & testing the API locally | Version specified in `go.mod` |
| **Docker Desktop** | Container builds, `kind`, local gateway | Running daemon |
| **`jq` & `curl`** | Smoke tests & release-gate script | Standard CLI tools |
| **`kubectl` & `kind`** | Local Kubernetes deployment | Optional (for K8s workflow) |
| **Terraform & AWS CLI** | Provisioning AWS ECR | Optional (for cloud registry) |

---

## Setup & Installation

### 1. Clone the Repository

**macOS / Linux:**
```bash
git clone https://github.com/dxhxm/rafter.git
cd rafter
```

**Windows (PowerShell):**
```powershell
git clone https://github.com/dxhxm/rafter.git
cd rafter
```

### 2. Install Tooling (if not already installed)

**macOS (Homebrew):**
```bash
brew install go jq kubectl kind terraform awscli
# Install Docker Desktop from https://docs.docker.com/desktop/
```

**Windows (winget):**
```powershell
winget install GoLang.Go
winget install jqlang.jq
winget install Kubernetes.kubectl
winget install Kubernetes.kind
winget install Hashicorp.Terraform
winget install Amazon.AWSCLI
# Install Docker Desktop from https://docs.docker.com/desktop/
```

### 3. Run Rafter Locally

**macOS / Linux:**
```bash
make run
# In another terminal:
curl -i http://localhost:8080/health
make smoke
```

**Windows (PowerShell):**
```powershell
go run ./cmd/rafter
# In another terminal:
curl.exe -i http://localhost:8080/health
```

Run the automated test suite:
```bash
go test -race ./...
```

---

## API Reference

The full OpenAPI 3.0.3 contract lives in [`api/openapi.yaml`](api/openapi.yaml) and is verified against the Go router by `internal/api/openapi_test.go`.

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/health` | Health check for local verification and Kubernetes probes |
| `POST` | `/api/v1/releases` | Submit and evaluate a release (`201` even when `decision` is `FAIL`) |
| `GET` | `/api/v1/releases` | List recent release records (`?limit=1..100`) |
| `GET` | `/api/v1/releases/{id}` | Fetch a single release record (`404` if unknown) |
| `GET` | `/api/v1/policies` | Inspect the active release policy |

> **Design Note:** HTTP `201 Created` means the request was valid and evaluated. Pipelines must inspect the `decision` field (`PASS`, `WARN`, or `FAIL`) to decide whether to proceed.

### Quick Example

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

---

## Deployment & Integrations

### Docker
```bash
make docker-build
make docker-run          # Persists SQLite data in the "rafter-data" Docker volume
```

### Local Kubernetes (`kind`)
```bash
kind create cluster --name rafter
make docker-build
kind load docker-image rafter:local --name rafter
make k8s-apply           # Applies Namespace, ConfigMap, PVC, Deployment, Service
make k8s-status
make k8s-port-forward    # Exposes service/rafter on localhost:8081
```
* **Configuration:** `deployments/kubernetes/configmap.yaml` mounts `policies/default.yaml` read-only at `/etc/rafter/policy`. Run `kubectl rollout restart deployment/rafter -n rafter` after editing the ConfigMap.
* **Persistence:** `deployments/kubernetes/pvc.yaml` backs `/data/rafter.db` with a 256Mi `ReadWriteOnce` volume so release history survives pod restarts.
* **Resilience:** Configured with `startupProbe`, `readinessProbe`, `livenessProbe` on `/health`, plus CPU (`50m`/`250m`) and memory (`32Mi`/`128Mi`) requests and limits.

### Terraform (AWS ECR)
```bash
cp terraform/environments/dev/terraform.tfvars.example terraform/environments/dev/terraform.tfvars
export AWS_ACCESS_KEY_ID="..."
export AWS_SECRET_ACCESS_KEY="..."
make tf-init
make tf-validate
make tf-plan
make tf-apply
```
* Manages an encrypted AWS ECR repository with immutable image tags and automatic lifecycle cleanup.
* Also includes a reusable GitHub OIDC IAM module under `terraform/modules/github-oidc` for keyless CI authentication.

### API Gateway (WSO2 API Platform)
Rafter intentionally delegates authentication and rate limiting to an API gateway. It has been integrated with the **WSO2 API Platform** (hosted control plane + local Self-Hosted Gateway `v1.2.0`) enforcing **API Key Auth** (`API-Key` header) and **Rate Limiting** (`5 req/min`). See [`docs/gateway-notes.md`](docs/gateway-notes.md) for setup details and verification logs.

### CI/CD Release Gate (GitHub Actions)
* **`.github/workflows/ci.yaml`**: Runs `gofmt`, `go mod tidy`, `go vet`, `go test -race`, builds and smoke-tests the Docker image, and pushes SHA-tagged images to ECR on `main`.
* **`.github/workflows/release-check.yaml`**: Runs `unit-tests` and `terraform-validation`, evaluates the release via [`scripts/release-gate.sh`](scripts/release-gate.sh), and gates the downstream `deploy` job on Rafter's decision (includes a manual `simulate_failure` toggle to test blocked releases).

---

## Teardown & Cleanup

```bash
# Remove Rafter manifests from Kubernetes
make k8s-clean

# Delete the local kind cluster
kind delete cluster --name rafter

# Destroy Terraform-managed AWS resources
make tf-destroy

# Remove local build artifacts
make clean
```
