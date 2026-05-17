#!/usr/bin/env bash
# demo-external-mimo.sh
# One-click demo: external MiMo mode for AI Workflow Workbench
# This script checks health, creates a demo workflow, generates an external token,
# runs external-agent-mock in MiMo mode, triggers delivery, and prints the results.

set -euo pipefail

BASE_URL="${WORKBENCH_BASE_URL:-http://localhost:8080}"
JWT="${WORKBENCH_JWT:-}"
MIMO_API_KEY="${MIMO_API_KEY:-}"
MIMO_MODEL="${MIMO_MODEL:-MiMo-7B-RL}"
WORKFLOW_ID="${WORKFLOW_ID:-0}"
SKIP_CREATE=false

for arg in "$@"; do
    case "$arg" in
        --skip-create) SKIP_CREATE=true ;;
        --workflow-id=*) WORKFLOW_ID="${arg#*=}" ;;
        --base-url=*) BASE_URL="${arg#*=}" ;;
        --mimo-model=*) MIMO_MODEL="${arg#*=}" ;;
    esac
done

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo ""
echo "========================================"
echo " AI Workflow Workbench - External MiMo Demo"
echo "========================================"
echo ""

# --- Step 1: Check health ---
echo "[1/7] Checking Workbench health..."
if curl -sf "$BASE_URL/health" > /dev/null 2>&1; then
    echo "  OK: Backend is running"
else
    echo "  FAIL: Cannot reach $BASE_URL/health"
    echo "  Start the backend first: cd backend && go run ./cmd/server"
    exit 1
fi

# --- Step 2: Check external-agent-mock ---
echo "[2/7] Checking external-agent-mock..."
MOCK_BIN=""
for candidate in \
    "$PROJECT_DIR/tools/external-agent-mock/external-agent-mock" \
    "$PROJECT_DIR/tools/external-agent-mock/external-agent-mock.exe"; do
    if [ -x "$candidate" ] || [ -f "$candidate" ]; then
        MOCK_BIN="$candidate"
        break
    fi
done

if [ -z "$MOCK_BIN" ]; then
    echo "  Building external-agent-mock..."
    cd "$PROJECT_DIR/tools/external-agent-mock"
    go build -o external-agent-mock . 2>/dev/null || true
    MOCK_BIN="$PROJECT_DIR/tools/external-agent-mock/external-agent-mock"
    cd "$SCRIPT_DIR"
fi

if [ ! -x "$MOCK_BIN" ]; then
    echo "  FAIL: Cannot find or build external-agent-mock"
    exit 1
fi
echo "  OK: Found $MOCK_BIN"

# --- Step 3: Check MIMO_API_KEY ---
echo "[3/7] Checking MiMo configuration..."
if [ -z "$MIMO_API_KEY" ]; then
    echo "  FAIL: MIMO_API_KEY is required"
    echo "  Set it: export MIMO_API_KEY='sk-your-key'"
    exit 1
fi
echo "  OK: MiMo API key configured (model: $MIMO_MODEL)"

# --- Step 4: Check JWT ---
echo "[4/7] Checking authentication..."
if [ -z "$JWT" ]; then
    echo "  No JWT provided. Attempting login as 'local' user..."
    LOGIN_RESP=$(curl -sf -X POST "$BASE_URL/auth/login" \
        -H "Content-Type: application/json" \
        -d '{"username":"local","password":"local"}' 2>/dev/null || echo "{}")
    JWT=$(echo "$LOGIN_RESP" | grep -o '"token":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -n "$JWT" ]; then
        echo "  OK: Logged in as 'local'"
    else
        echo "  WARN: Auto-login failed. Set WORKBENCH_JWT"
    fi
fi

# --- Step 5: Create or reuse workflow ---
echo "[5/7] Preparing demo workflow..."
if [ "$WORKFLOW_ID" -gt 0 ] 2>/dev/null; then
    echo "  Using existing workflow #$WORKFLOW_ID"
elif [ "$SKIP_CREATE" = true ]; then
    echo "  No workflow ID and --skip-create set. Please provide WORKFLOW_ID."
    exit 1
else
    echo "  Creating demo workflow via analyze..."
    RESP=$(curl -sf -X POST "$BASE_URL/api/workflows/analyze" \
        -H "Authorization: Bearer $JWT" \
        -H "Content-Type: application/json" \
        -d '{"original_requirement":"Build a simple REST API for user management with CRUD operations, validation, and error handling. Include code, tests, and API documentation.","model_provider_id":1}' \
        --max-time 120 2>/dev/null || echo "{}")
    
    # Extract workflow ID from response
    WORKFLOW_ID=$(echo "$RESP" | grep -o '"id":[0-9]*' | head -1 | cut -d: -f2)
    if [ -z "$WORKFLOW_ID" ] || [ "$WORKFLOW_ID" = "0" ]; then
        echo "  FAIL: Could not create workflow"
        echo "  Response: $RESP"
        exit 1
    fi
    echo "  OK: Created workflow #$WORKFLOW_ID"
fi

# --- Step 6: Generate external control token ---
echo "[6/7] Generating external control token..."
TOKEN_RESP=$(curl -sf -X POST "$BASE_URL/api/workflows/$WORKFLOW_ID/external-control/enable" \
    -H "Authorization: Bearer $JWT" \
    -H "Content-Type: application/json" \
    -d '{"read_only":false,"external_orchestrator_name":"MiMo Demo","external_orchestrator_source":"mimo","expires_in_hours":1,"scopes":["read_state","read_nodes","request_context","write_output","write_artifact","trigger_delivery"]}' \
    --max-time 10 2>/dev/null || echo "{}")

EXT_TOKEN=$(echo "$TOKEN_RESP" | grep -o '"token":"[^"]*"' | head -1 | cut -d'"' -f4)
if [ -z "$EXT_TOKEN" ]; then
    echo "  FAIL: Could not generate token"
    echo "  Response: $TOKEN_RESP"
    exit 1
fi
echo "  OK: Token generated"

# --- Step 7: Run external-agent-mock in MiMo mode ---
echo "[7/7] Running external-agent-mock (MiMo mode)..."
export WORKBENCH_BASE_URL="$BASE_URL"
export WORKBENCH_WORKFLOW_ID="$WORKFLOW_ID"
export WORKBENCH_EXTERNAL_TOKEN="$EXT_TOKEN"
export MIMO_API_KEY
export MIMO_MODEL

"$MOCK_BIN" run -provider mimo || {
    echo "  WARN: MiMo execution encountered an issue"
}

# --- Trigger delivery ---
echo ""
echo "Triggering delivery package..."
curl -sf -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/delivery/package" \
    -H "Authorization: Bearer $EXT_TOKEN" \
    -H "Content-Type: application/json" \
    -d '{"external_trace_id":"demo-mimo"}' \
    --max-time 10 > /dev/null 2>&1 && echo "  OK: Delivery packaged" || echo "  WARN: Delivery packaging issue"

# --- Summary ---
echo ""
echo "========================================"
echo " Demo Complete!"
echo "========================================"
echo ""
echo "  Workflow:       #$WORKFLOW_ID"
echo "  Web Canvas:     $BASE_URL/workflows/$WORKFLOW_ID"
echo "  DeliveryCenter: $BASE_URL/workflows/$WORKFLOW_ID (Delivery tab)"
echo "  External API:   $BASE_URL/api/external/workflows/$WORKFLOW_ID"
echo ""
echo "Open the Web Canvas in your browser to see the results."
