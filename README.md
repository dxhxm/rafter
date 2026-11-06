# Rafter

![CI](https://github.com/dxhxm/rafter/actions/workflows/ci.yaml/badge.svg)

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

## API contract
The OpenAPI 3.0 definition is in [`api/openapi.yaml`](api/openapi.yaml).
A test (`internal/api/openapi_test.go`) checks that the documented operations
are served and the enums match the code.

## Docker
    make docker-build
    make docker-run          # data persists in the "rafter-data" volume
    make smoke               # in another terminal

The image is a static Go binary on distroless, running as a non-root user (UID 65532).
SQLite data is stored in `/data`; mount a volume there or history is lost when the container is removed.

## CI
`.github/workflows/ci.yaml` runs on every push to `main` and every pull request:
gofmt, `go mod tidy`, `go vet`, tests with the race detector, then a Docker build and smoke test.

## Infrastructure (Terraform)
The ECR repository is managed with Terraform in `terraform/environments/dev`,
using the reusable module in `terraform/modules/ecr`.

    cp terraform/environments/dev/terraform.tfvars.example terraform/environments/dev/terraform.tfvars
    export AWS_ACCESS_KEY_ID="..."
    export AWS_SECRET_ACCESS_KEY="..."
    make tf-init
    make tf-validate
    make tf-plan
    make tf-apply
    make tf-destroy        # remove everything this configuration created

Credentials come from an IAM user's access key, set as environment variables.
State files, plan files and `terraform.tfvars` are gitignored: they can contain
sensitive values and must never be committed. Commit `.terraform.lock.hcl`.

## A note on CI authentication
GitHub Actions authenticates to AWS with a scoped IAM user access key
(`rafter-ci`, limited to push/pull on the `rafter` ECR repository), stored
as encrypted GitHub secrets. The project also includes a complete, working
Terraform module for GitHub OIDC federation (`terraform/modules/github-oidc`),
which is the preferred approach and avoids long-lived keys entirely — it is
not deployed here because this AWS account is a member account inside an
organization whose Service Control Policy explicitly denies
`iam:CreateOpenIDConnectProvider`. On an unrestricted AWS account, swap the
access-key step in `ci.yaml` for the OIDC `role-to-assume` step and apply
that module instead.

## Image publishing
On every push to `main`, CI builds the image, smoke-tests it, then pushes it
to ECR tagged with the commit SHA (e.g. `rafter:abc1234...`). Because the
repository uses immutable tags, re-running a workflow for an already-pushed
commit is detected and the push step is skipped rather than failing.
Pull requests never authenticate to AWS at all.

## Local Kubernetes
    kind create cluster --name rafter
    make docker-build
    kind load docker-image rafter:local --name rafter
    kubectl apply -k deployments/kubernetes
    kubectl get pods -n rafter
    kubectl port-forward -n rafter service/rafter 8080:8080

No registry is needed: `kind load docker-image` loads the image directly
into the local cluster's container runtime.

## Configuration and persistence
Rafter's environment variables and policy file come from a ConfigMap
(`deployments/kubernetes/configmap.yaml`), and the SQLite database lives on
a PersistentVolumeClaim (`deployments/kubernetes/pvc.yaml`), so release
history survives a pod restart. Editing the ConfigMap requires
`kubectl rollout restart deployment/rafter -n rafter` to take effect —
existing pods don't pick up ConfigMap changes automatically.