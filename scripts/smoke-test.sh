#!/usr/bin/env bash
# End-to-end check against a RUNNING Rafter. Start it first with `make run`.
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
SHA="0123456789abcdef0123456789abcdef01234567"

PASS_BODY='{"repository":"example/my-app","commit_sha":"'$SHA'","checks":[{"name":"unit-tests","status":"passed","required":true},{"name":"terraform-validation","status":"passed","required":true}]}'
FAIL_BODY='{"repository":"example/my-app","commit_sha":"'$SHA'","checks":[{"name":"unit-tests","status":"failed","required":true},{"name":"terraform-validation","status":"passed","required":true}]}'

fail() { echo "FAIL: $*"; exit 1; }

# expect_status <expected> <label> <curl args...>
expect_status() {
  local expected="$1" label="$2"; shift 2
  local code
  code=$(curl -sS -o /dev/null -w '%{http_code}' "$@")
  [[ "$code" == "$expected" ]] || fail "$label (expected $expected, got $code)"
  echo "ok:   $label ($code)"
}

post_release() {
  curl -sS -X POST "$BASE_URL/api/v1/releases" \
    -H "Content-Type: application/json" -d "$1"
}

extract_id() { sed -n 's/.*"release_id":"\([^"]*\)".*/\1/p'; }

echo "== Health"
expect_status 200 "GET /health" "$BASE_URL/health"

echo "== Submit a PASS release"
resp=$(post_release "$PASS_BODY")
echo "$resp" | grep -q '"decision":"PASS"' || fail "expected PASS, got: $resp"
pass_id=$(echo "$resp" | extract_id)
[[ -n "$pass_id" ]] || fail "no release_id in response"
echo "ok:   PASS decision, id=$pass_id"

echo "== Submit a FAIL release (still HTTP 201)"
expect_status 201 "POST failing release returns 201" \
  -X POST "$BASE_URL/api/v1/releases" -H "Content-Type: application/json" -d "$FAIL_BODY"
resp=$(post_release "$FAIL_BODY")
echo "$resp" | grep -q '"decision":"FAIL"' || fail "expected FAIL, got: $resp"
echo "ok:   FAIL decision"

echo "== Read it back"
expect_status 200 "GET release by id" "$BASE_URL/api/v1/releases/$pass_id"
expect_status 404 "GET unknown id" "$BASE_URL/api/v1/releases/rel-doesnotexist"
expect_status 200 "GET release list" "$BASE_URL/api/v1/releases?limit=5"
expect_status 400 "GET list with bad limit" "$BASE_URL/api/v1/releases?limit=0"
expect_status 200 "GET policies" "$BASE_URL/api/v1/policies"

echo "== Invalid request"
expect_status 400 "POST invalid release returns 400" \
  -X POST "$BASE_URL/api/v1/releases" -H "Content-Type: application/json" \
  -d '{"repository":"bad","commit_sha":"123","checks":[]}'

echo
echo "All smoke checks passed."