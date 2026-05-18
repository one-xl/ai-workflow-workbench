#!/usr/bin/env bash
# demo-status-overview-telemetry.sh
# End-to-end demo: Status Overview + Telemetry mode

set -e

BASE_URL="${WORKBENCH_BASE_URL:-http://localhost:8080}"
PROMPT="${1:-帮我做一个个人订阅管理系统}"
AGENT_NAME="${2:-MiMo}"

echo ""
echo "========================================"
echo " Status Overview + Telemetry Demo"
echo "========================================"
echo ""

# --- Step 1: Health check ---
echo "[1/8] Checking Workbench health..."
HEALTH=$(curl -s "$BASE_URL/health" 2>/dev/null || echo "FAIL")
if echo "$HEALTH" | grep -q '"status":"ok"'; then
    echo "  OK: Backend is running"
else
    echo "  FAIL: Cannot reach $BASE_URL/health"
    echo "  Start the backend first: cd backend && go run ./cmd/server"
    exit 1
fi

# --- Step 2: workflow_entry ---
echo "[2/8] Calling workflow_entry..."
ENTRY=$(curl -s -X POST "$BASE_URL/api/external/workflow-entry" \
    -H "Content-Type: application/json" \
    -d "{\"user_prompt\":\"$PROMPT\",\"agent_name\":\"$AGENT_NAME\",\"agent_source\":\"api\"}")
TASK_TYPE=$(echo "$ENTRY" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['detected_task_type'])" 2>/dev/null || echo "coding")
DELIVERY_TYPE=$(echo "$ENTRY" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['recommended_delivery_type'])" 2>/dev/null || echo "code_project")
echo "  Task type: $TASK_TYPE"
echo "  Recommended: $DELIVERY_TYPE / telemetry"

# --- Step 3: create_workflow_from_prompt ---
echo "[3/8] Creating workflow from prompt..."
CREATED=$(curl -s -X POST "$BASE_URL/api/external/workflows/create-from-prompt" \
    -H "Content-Type: application/json" \
    -d "{\"user_prompt\":\"$PROMPT\",\"agent_name\":\"$AGENT_NAME\",\"agent_source\":\"api\"}")
WORKFLOW_ID=$(echo "$CREATED" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['workflow']['workflow_id'])" 2>/dev/null)
TOKEN=$(echo "$CREATED" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['token'])" 2>/dev/null)
WEB_URL=$(echo "$CREATED" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['workflow']['web_url'])" 2>/dev/null)
DISPLAY_MODE=$(echo "$CREATED" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['workflow']['display_mode'])" 2>/dev/null)
CTRL_STYLE=$(echo "$CREATED" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['workflow']['agent_control_style'])" 2>/dev/null)

echo "  Workflow ID: $WORKFLOW_ID"
echo "  Display mode: $DISPLAY_MODE"
echo "  Agent control style: $CTRL_STYLE"
echo "  Token: ${TOKEN:0:8}..."

AUTH="Authorization: Bearer $TOKEN"

# --- Step 4: Get nodes ---
echo "[4/8] Reading workflow nodes..."
NODES=$(curl -s "$BASE_URL/api/external/workflows/$WORKFLOW_ID/nodes" -H "$AUTH")
NODE_COUNT=$(echo "$NODES" | python3 -c "import sys,json; print(len(json.load(sys.stdin)['data']['nodes']))" 2>/dev/null || echo "0")
echo "  Found $NODE_COUNT nodes"

# Extract node IDs
NODE_IDS=($(echo "$NODES" | python3 -c "
import sys,json
nodes = json.load(sys.stdin)['data']['nodes']
for n in nodes:
    print(n['id'])
" 2>/dev/null))

NODE_TITLES=($(echo "$NODES" | python3 -c "
import sys,json
nodes = json.load(sys.stdin)['data']['nodes']
for n in nodes:
    print(n['title'])
" 2>/dev/null))

# --- Step 5: report_progress ---
echo "[5/8] Reporting progress..."

report_progress() {
    local node_id=$1
    local progress=$2
    local message=$3
    curl -s -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/telemetry/progress" \
        -H "$AUTH" \
        -H "Content-Type: application/json" \
        -d "{\"node_id\":$node_id,\"status\":\"running\",\"progress\":$progress,\"message\":\"$message\",\"agent_name\":\"$AGENT_NAME\",\"executor_type\":\"external_mimo\"}" > /dev/null
    echo "  Node [$node_id]: $progress% - $message"
}

if [ ${#NODE_IDS[@]} -ge 1 ]; then
    report_progress "${NODE_IDS[0]}" 20 "正在分析需求"
    sleep 0.5
fi
if [ ${#NODE_IDS[@]} -ge 2 ]; then
    report_progress "${NODE_IDS[1]}" 40 "正在设计架构"
    sleep 0.5
fi
if [ ${#NODE_IDS[@]} -ge 5 ]; then
    report_progress "${NODE_IDS[4]}" 70 "正在生成后端代码"
    sleep 0.5
fi
if [ ${#NODE_IDS[@]} -ge 8 ]; then
    report_progress "${NODE_IDS[7]}" 90 "正在打包交付"
fi

# --- Step 6: complete_node ---
echo "[6/8] Completing backend code node..."
CODE_NODE_ID=""
for i in "${!NODE_IDS[@]}"; do
    TITLE="${NODE_TITLES[$i]}"
    if echo "$TITLE" | grep -q "后端"; then
        CODE_NODE_ID="${NODE_IDS[$i]}"
        break
    fi
done

if [ -n "$CODE_NODE_ID" ]; then
    curl -s -X POST "$BASE_URL/api/external/workflows/$WORKFLOW_ID/telemetry/complete" \
        -H "$AUTH" \
        -H "Content-Type: application/json" \
        -d "{
            \"node_id\":$CODE_NODE_ID,
            \"status\":\"completed\",
            \"output_summary\":\"后端代码生成完成\",
            \"workspace\":{\"mode\":\"local_folder\",\"path\":\"/home/demo/todo-api\"},
            \"delivery\":{\"open_mode\":\"open_folder\"},
            \"artifacts\":[
                {\"artifact_type\":\"code_file\",\"title\":\"main.go\",\"content_text\":\"package main\\nfunc main() {}\",\"format\":\"go\"},
                {\"artifact_type\":\"code_file\",\"title\":\"README.md\",\"content_text\":\"# Todo API\",\"format\":\"markdown\"}
            ],
            \"agent_name\":\"$AGENT_NAME\",
            \"executor_type\":\"external_mimo\"
        }" > /dev/null
    echo "  Node [$CODE_NODE_ID] completed with 2 artifacts"
else
    echo "  Skipped: no backend code node found"
fi

# --- Step 7: Verify ---
echo "[7/8] Verifying workflow state..."
STATE=$(curl -s "$BASE_URL/api/external/workflows/$WORKFLOW_ID/state" -H "$AUTH")
STATUS=$(echo "$STATE" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['status'])" 2>/dev/null || echo "unknown")
PROGRESS=$(echo "$STATE" | python3 -c "import sys,json; print(json.load(sys.stdin)['data']['progress'])" 2>/dev/null || echo "0")
echo "  Status: $STATUS"
echo "  Progress: $PROGRESS%"

# --- Step 8: Print URL ---
echo "[8/8] Done!"
echo ""
echo "========================================"
echo " Open Status Overview in browser:"
echo " $WEB_URL"
echo "========================================"
echo ""
echo "Or open full canvas:"
echo " $BASE_URL/workflows/$WORKFLOW_ID?view=full_canvas"
echo ""
