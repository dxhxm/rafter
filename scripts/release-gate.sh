#!/usr/bin/env bash
# Submit CI check results to Rafter and enforce the returned release decision.
#
# Usage:
#   RAFTER_URL="http://localhost:8080" \
#   REPOSITORY="dxhxm/rafter" \
#   COMMIT_SHA="0123456789abcdef0123456789abcdef01234567" \
#   UNIT_TESTS_STATUS="passed" \
#   TERRAFORM_VALIDATION_STATUS="passed" \
#   bash scripts/release-gate.sh
#
# Optional environment variables:
#   RAFTER_API_KEY       - Sent as the `API-Key` header (for WSO2 API Platform Gateway)
#   RAFTER_CURL_INSECURE - Set to "true" to pass -k to curl (local self-signed TLS only)

set -euo pipefail

RAFTER_URL="${RAFTER_URL:-http://localhost:8080}"
REPOSITORY="${REPOSITORY:?REPOSITORY must be set (e.g. owner/repo)}"
COMMIT_SHA="${COMMIT_SHA:?COMMIT_SHA must be set (40-char git commit SHA)}"
UNIT_TESTS_STATUS="${UNIT_TESTS_STATUS:-}"
TERRAFORM_VALIDATION_STATUS="${TERRAFORM_VALIDATION_STATUS:-}"
RAFTER_API_KEY="${RAFTER_API_KEY:-}"
RAFTER_CURL_INSECURE="${RAFTER_CURL_INSECURE:-false}"

# Build the checks array dynamically so missing checks are genuinely omitted
# (allowing Rafter's fail-closed policy to catch missing required checks).
checks_json="[]"

if [[ -n "$UNIT_TESTS_STATUS" ]]; then
  checks_json=$(jq -n --argjson arr "$checks_json" --arg status "$UNIT_TESTS_STATUS" \
    '$arr + [{name: "unit-tests", status: $status, required: true}]')
fi

if [[ -n "$TERRAFORM_VALIDATION_STATUS" ]]; then
  checks_json=$(jq -n --argjson arr "$checks_json" --arg status "$TERRAFORM_VALIDATION_STATUS" \
    '$arr + [{name: "terraform-validation", status: $status, required: true}]')
fi

payload=$(jq -n \
  --arg repo "$REPOSITORY" \
  --arg sha "$COMMIT_SHA" \
  --argjson checks "$checks_json" \
  '{repository: $repo, commit_sha: $sha, checks: $checks}')

echo "==> Submitting release evidence to $RAFTER_URL/api/v1/releases"
echo "$payload" | jq .

curl_args=(
  -sS
  -X POST
  "$RAFTER_URL/api/v1/releases"
  -H "Content-Type: application/json"
  -d "$payload"
  -w "\n%{http_code}"
)

if [[ -n "$RAFTER_API_KEY" ]]; then
  curl_args+=(-H "API-Key: $RAFTER_API_KEY")
fi

if [[ "$RAFTER_CURL_INSECURE" == "true" ]]; then
  curl_args+=(-k)
fi

raw_response=$(curl "${curl_args[@]}")
http_code=$(echo "$raw_response" | tail -n1)
body=$(echo "$raw_response" | sed '$d')

echo "==> HTTP Status: $http_code"

if [[ "$http_code" != "201" ]]; then
  echo "BLOCKED: Rafter API did not return HTTP 201 (got $http_code)."
  echo "$body"
  exit 1
fi

release_id=$(echo "$body" | jq -r '.release_id // "unknown"')
decision=$(echo "$body" | jq -r '.decision // "UNKNOWN"')
message=$(echo "$body" | jq -r '.message // ""')
policy_version=$(echo "$body" | jq -r '.policy_version // "unknown"')

echo "==> Release ID:     $release_id"
echo "==> Policy Version: $policy_version"
echo "==> Decision:       $decision"
echo "==> Message:        $message"

findings_count=$(echo "$body" | jq '.findings | length')
if [[ "$findings_count" -gt 0 ]]; then
  echo "==> Findings:"
  echo "$body" | jq -r '.findings[] | "  - [\(.severity)] \(.check): \(.message)"'
fi

case "$decision" in
  PASS)
    echo "RELEASE GATE PASSED — proceeding."
    exit 0
    ;;
  WARN)
    echo "RELEASE GATE PASSED WITH WARNINGS — proceeding."
    exit 0
    ;;
  FAIL)
    echo "RELEASE GATE BLOCKED — stopping deployment."
    exit 1
    ;;
  *)
    echo "RELEASE GATE BLOCKED — unexpected decision: $decision"
    exit 1
    ;;
esac
