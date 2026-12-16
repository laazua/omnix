#!/usr/bin/env bash
set -euo pipefail

# 沙箱联调：X.509 Root CA -> (Intermediate签发演示) + mTLS + agent pull/result + 策略/限流
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP="${TMPDIR:-/tmp}/omnix-ca-sandbox"
mkdir -p "$TMP"
cd "$ROOT_DIR"

export OMNIX_ADDR="127.0.0.1:18443"
export OMNIX_DB="$TMP/omnix.db"
export OMNIX_WEB_DIST="$ROOT_DIR/web/dist"
export OMNIX_ENCRYPTION_KEY="sandbox-encryption-key-123456"
export OMNIX_CA_AGENT_TOKEN="sandbox-agent-token"
export OMNIX_CA_CLIENT_CA_FILE="$TMP/root.crt"
export OMNIX_CA_SIGN_RATE_LIMIT="60"
export OMNIX_TLS_CERT_FILE="$TMP/server.crt"
export OMNIX_TLS_KEY_FILE="$TMP/server.key"

echo "[1/6] build"
go build -o "$TMP/omnix" ./cmd/omnix
go build -o "$TMP/ca-agent" ./cmd/ca-agent

echo "[2/6] X.509 chain: root -> intermediate -> client(server demo also)"
"$TMP/ca-agent" init-root -cert "$TMP/root.crt" -key "$TMP/root.key" -cn sandbox-root -days 7
"$TMP/ca-agent" issue-intermediate -root-cert "$TMP/root.crt" -root-key "$TMP/root.key" -cert "$TMP/int.crt" -key "$TMP/int.key" -cn sandbox-intermediate -days 7
"$TMP/ca-agent" issue-client -ca-cert "$TMP/int.crt" -ca-key "$TMP/int.key" -cert "$TMP/agent-int.crt" -key "$TMP/agent-int.key" -cn sandbox-agent -days 1
"$TMP/ca-agent" verify -ca-cert "$TMP/int.crt" -cert "$TMP/agent-int.crt"
# for live mTLS sandbox use root-signed leafs (no chain delivery complexity); chain issuance verified above
"$TMP/ca-agent" issue-server -ca-cert "$TMP/root.crt" -ca-key "$TMP/root.key" -cert "$TMP/server.crt" -key "$TMP/server.key" -cn localhost -dns localhost -ips 127.0.0.1 -days 1
"$TMP/ca-agent" issue-client -ca-cert "$TMP/root.crt" -ca-key "$TMP/root.key" -cert "$TMP/agent.crt" -key "$TMP/agent.key" -cn sandbox-agent -days 1
"$TMP/ca-agent" verify -ca-cert "$TMP/root.crt" -cert "$TMP/agent.crt"

echo "[3/6] ssh signer key + policy (最小通配规则)"
"$TMP/ca-agent" init -key "$TMP/ca_signer"
cat > "$TMP/policy.json" <<'JSON'
{
  "allowed_modes": ["user", "host"],
  "allowed_principals": ["deploy", "root", "sandbox-*"],
  "max_ttl_seconds": 600
}
JSON

echo "[4/6] start omnix (HTTPS + mTLS client verify)"
"$TMP/omnix" >"$TMP/omnix.log" 2>&1 &
OMNIX_PID=$!
AGENT_PID=""
cleanup() {
  kill "${AGENT_PID:-0}" 2>/dev/null || true
  kill "${OMNIX_PID:-0}" 2>/dev/null || true
}
trap cleanup EXIT
for i in $(seq 1 80); do
  code=$(curl -sk -o /dev/null -w "%{http_code}" --cert "$TMP/agent.crt" --key "$TMP/agent.key" --cacert "$TMP/root.crt" "https://127.0.0.1:18443/api/me" 2>/dev/null || true)
  if [ "$code" = "200" ] || [ "$code" = "401" ]; then break; fi
  sleep 0.2
done
test -f "$OMNIX_DB"

echo "[5/6] start ca-agent (mTLS+token+policy)"
OMNIX_BASE_URL="https://127.0.0.1:18443" \
OMNIX_CA_AGENT_TOKEN="$OMNIX_CA_AGENT_TOKEN" \
OMNIX_CA_SIGNER_KEY_FILE="$TMP/ca_signer" \
OMNIX_CA_POLICY_FILE="$TMP/policy.json" \
OMNIX_MTLS_CERT_FILE="$TMP/agent.crt" \
OMNIX_MTLS_KEY_FILE="$TMP/agent.key" \
OMNIX_MTLS_CA_FILE="$TMP/root.crt" \
"$TMP/ca-agent" serve >"$TMP/agent.log" 2>&1 &
AGENT_PID=$!

echo "[6/6] insert sign request and wait for signed result"
REQ_ID="sandbox-$(date +%s)"
PUBKEY="$(cat "$TMP/ca_signer.pub")"
NOW="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
EXPIRES="$(python3 - <<'PY'
from datetime import datetime,timezone,timedelta
print((datetime.now(timezone.utc)+timedelta(minutes=2)).strftime('%Y-%m-%dT%H:%M:%SZ'))
PY
)"
sqlite3 "$OMNIX_DB" "INSERT INTO release_sign_request(request_id,task_id,task_run_id,credential_id,mode,public_key,principals_json,ttl_seconds,status,cert_pem,cert_meta_json,error_text,requested_by,created_at,updated_at,expires_at) VALUES('$REQ_ID',0,0,0,'user','$PUBKEY','[\"deploy\"]',300,'pending','','{}','','sandbox','$NOW','$NOW','$EXPIRES');"

for i in $(seq 1 40); do
  STATUS=$(sqlite3 "$OMNIX_DB" "SELECT status FROM release_sign_request WHERE request_id='$REQ_ID';")
  if [ "$STATUS" = "signed" ]; then
    echo "OK: request signed"
    sqlite3 "$OMNIX_DB" "SELECT request_id,status,substr(cert_pem,1,70) FROM release_sign_request WHERE request_id='$REQ_ID';"
    echo "sandbox logs: $TMP/omnix.log $TMP/agent.log"
    exit 0
  fi
  if [ "$STATUS" = "denied" ] || [ "$STATUS" = "error" ]; then
    echo "FAILED: status=$STATUS"
    sqlite3 "$OMNIX_DB" "SELECT request_id,status,error_text FROM release_sign_request WHERE request_id='$REQ_ID';"
    tail -n 40 "$TMP/agent.log" || true
    exit 1
  fi
  sleep 1
done

echo "TIMEOUT waiting for signature"
echo "=== omnix log ==="; tail -n 60 "$TMP/omnix.log" || true
echo "=== agent log ==="; tail -n 60 "$TMP/agent.log" || true
exit 1
