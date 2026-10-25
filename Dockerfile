# syntax=docker/dockerfile:1

# GO_VERSION must be at least the "go" line in go.mod. `make docker-build` and
# CI pass it automatically; the default is only a fallback.
ARG GO_VERSION=1.24

# ---------- Build stage ----------
FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

# Copy only the module files first so the dependency layer is cached
# until go.mod or go.sum changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
# CGO is off because the SQLite driver is pure Go. The result is a static binary.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/rafter ./cmd/rafter

# An empty data directory to copy into the final image with the right owner.
RUN mkdir -p /out/data

# ---------- Runtime stage ----------
# Distroless: no shell, no package manager, runs as a non-root user.
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=build /out/rafter /app/rafter
COPY policies/default.yaml /app/policies/default.yaml
COPY --from=build --chown=65532:65532 /out/data /data

ENV APP_ENV=production \
    APP_PORT=8080 \
    DATABASE_PATH=/data/rafter.db \
    POLICY_FILE=/app/policies/default.yaml

EXPOSE 8080

# Numeric user so Kubernetes can verify "runAsNonRoot" in Week 3.
USER 65532:65532

ENTRYPOINT ["/app/rafter"]