.PHONY: run build test test-race fmt vet tidy smoke docker-build docker-run \
        tf-init tf-fmt tf-validate tf-plan tf-apply tf-destroy \
        k8s-apply k8s-status k8s-port-forward k8s-clean clean

GO_VERSION := $(shell awk '/^go /{print $$2}' go.mod)
IMAGE ?= rafter:local
TF_DIR := terraform/environments/dev

run:
	go run ./cmd/rafter

build:
	go build -ldflags "-X main.version=dev" -o bin/rafter ./cmd/rafter

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

tidy:
	go mod tidy

smoke:
	./scripts/smoke-test.sh

docker-build:
	docker build --build-arg GO_VERSION=$(GO_VERSION) --build-arg VERSION=dev -t $(IMAGE) .

docker-run:
	docker run --rm --name rafter -p 8080:8080 -v rafter-data:/data $(IMAGE)

tf-init:
	terraform -chdir=$(TF_DIR) init

tf-fmt:
	terraform fmt -recursive terraform

tf-validate:
	terraform fmt -check -recursive terraform
	terraform -chdir=$(TF_DIR) validate

tf-plan:
	terraform -chdir=$(TF_DIR) plan

tf-apply:
	terraform -chdir=$(TF_DIR) apply

tf-destroy:
	terraform -chdir=$(TF_DIR) destroy

k8s-apply:
	kubectl apply -k deployments/kubernetes
	kubectl rollout status deployment/rafter -n rafter

k8s-status:
	kubectl get all,pvc,configmap -n rafter

k8s-port-forward:
	kubectl port-forward -n rafter service/rafter 8081:8080

k8s-clean:
	kubectl delete -k deployments/kubernetes --ignore-not-found

clean:
	rm -rf bin/