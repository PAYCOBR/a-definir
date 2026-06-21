#!/usr/bin/env bash
# Smoke driver for data-api. Builds, starts the server, probes all endpoints,
# then kills the server. Exits 0 on success, non-zero on any failure.
set -euo pipefail

PORT="${PORT:-18080}"
BASE="http://localhost:${PORT}"
BINARY="${BINARY:-/tmp/data-api-server-smoke}"
REPO_ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"

cleanup() { kill "$SERVER_PID" 2>/dev/null || true; }
trap cleanup EXIT

# 1. Build
echo "[build] compiling..."
cd "$REPO_ROOT"
go build -o "$BINARY" ./cmd/server/main.go

# 2. Start (auth disabled, no external deps needed for health probe)
echo "[start] launching on port $PORT..."
PORT="$PORT" OMNIAUTH_TOGGLE=false "$BINARY" &
SERVER_PID=$!

# 3. Wait for readiness
for i in $(seq 1 15); do
  if curl -sf "$BASE/health" >/dev/null 2>&1; then break; fi
  sleep 0.5
done

# 4. Smoke probes
echo "[probe] /health"
BODY=$(curl -sf "$BASE/health")
echo "  $BODY"
echo "$BODY" | grep -q '"status":"up"' || { echo "FAIL: /health unexpected body"; exit 1; }

echo "[probe] /swagger/doc.json"
curl -sf "$BASE/swagger/doc.json" | grep -q '"swagger"' || { echo "FAIL: swagger not served"; exit 1; }
echo "  OK"

echo "[probe] /verify/pf (expect 422, no document)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/verify/pf")
[ "$STATUS" = "422" ] || { echo "FAIL: expected 422 got $STATUS"; exit 1; }
echo "  HTTP $STATUS OK"

echo "[probe] /verify/pj (expect 422 — JSON missing)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/verify/pj")
[ "$STATUS" = "422" ] || { echo "FAIL: expected 422 got $STATUS"; exit 1; }
echo "  HTTP $STATUS OK"

echo "[probe] /verify/pf/image/document (expect 422, no body)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/verify/pf/image/document")
[ "$STATUS" = "422" ] || { echo "FAIL: expected 422 got $STATUS"; exit 1; }
echo "  HTTP $STATUS OK"

echo "[probe] /verify/pf/image/face (expect 422, no body)"
STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/verify/pf/image/face")
[ "$STATUS" = "422" ] || { echo "FAIL: expected 422 got $STATUS"; exit 1; }
echo "  HTTP $STATUS OK"

echo ""
echo "[ok] all probes passed"
