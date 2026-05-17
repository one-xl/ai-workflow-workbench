# Demo: External MiMo Mode

This guide walks through a one-click demo of the external MiMo execution mode. In this mode, the Workbench Web canvas acts as the visual Harness while a real MiMo model generates node output through the external control API.

## Prerequisites

1. **Workbench backend running** on `http://localhost:8080`
2. **External agent mock built**: `cd tools/external-agent-mock && go build .`
3. **MiMo API key** from [SiliconFlow](https://siliconflow.cn/) or compatible provider

## Quick Start

### PowerShell (Windows)

```powershell
$env:MIMO_API_KEY = "sk-your-mimo-api-key"
.\scripts\demo-external-mimo.ps1
```

### Bash (Linux/macOS)

```bash
export MIMO_API_KEY="sk-your-mimo-api-key"
bash scripts/demo-external-mimo.sh
```

## What The Script Does

1. **Health check** — Verifies the Workbench backend is running
2. **Binary check** — Locates or builds `external-agent-mock`
3. **API key check** — Confirms `MIMO_API_KEY` is set
4. **Authentication** — Logs in as `local` user or uses provided JWT
5. **Workflow creation** — Creates a demo workflow via the analyze API (or reuses an existing one)
6. **Token generation** — Generates an external control token with full write scopes
7. **MiMo execution** — Runs `external-agent-mock run -provider mimo` which:
   - Reads workflow state and node list
   - Selects the first pending/failed node
   - Requests progressive context from the Harness
   - Calls MiMo to generate output
   - Writes output and artifacts back to Workbench
   - Reports external events
8. **Delivery** — Triggers delivery packaging
9. **Summary** — Prints the Web Canvas and DeliveryCenter URLs

## Manual Steps

### 1. Create a Workflow

```bash
curl -X POST http://localhost:8080/api/workflows/analyze \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "original_requirement": "Build a simple REST API for user management",
    "model_provider_id": 1
  }'
```

### 2. Enable External Control

```bash
curl -X POST http://localhost:8080/api/workflows/1/external-control/enable \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{
    "read_only": false,
    "external_orchestrator_name": "MiMo Demo",
    "external_orchestrator_source": "mimo",
    "expires_in_hours": 1,
    "scopes": ["read_state","read_nodes","request_context","write_output","write_artifact","trigger_delivery"]
  }'
```

Save the returned `token`.

### 3. Run MiMo Mode

```bash
export WORKBENCH_BASE_URL=http://localhost:8080
export WORKBENCH_WORKFLOW_ID=1
export WORKBENCH_EXTERNAL_TOKEN=<your_token>
export MIMO_API_KEY=<your_key>
export MIMO_MODEL=MiMo-7B-RL

./tools/external-agent-mock/external-agent-mock run -provider mimo
```

### 4. Trigger Delivery

```bash
curl -X POST http://localhost:8080/api/external/workflows/1/delivery/package \
  -H "Authorization: Bearer $EXT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"external_trace_id":"mimo-demo"}'
```

### 5. View Results

Open `http://localhost:8080/workflows/1` in your browser. The canvas shows:
- Nodes with their generated output
- External events in the External Events panel
- Artifacts in the DeliveryCenter (Delivery tab)

## Script Parameters

| Parameter | PowerShell | Bash | Default | Description |
|-----------|-----------|------|---------|-------------|
| Base URL | `-BaseUrl` | `WORKBENCH_BASE_URL` | `http://localhost:8080` | Workbench backend URL |
| JWT | `-Jwt` | `WORKBENCH_JWT` | (auto-login) | Authentication token |
| MiMo Key | `-MimoApiKey` | `MIMO_API_KEY` | (required) | MiMo API key |
| MiMo Model | `-MimoModel` | `MIMO_MODEL` | `MiMo-7B-RL` | Model name |
| Workflow ID | `-WorkflowId` | `WORKFLOW_ID` | `0` (create new) | Reuse existing workflow |
| Skip Create | `-SkipCreate` | `--skip-create` | `false` | Don't auto-create workflow |

## Troubleshooting

| Error | Cause | Fix |
|-------|-------|-----|
| `Cannot reach health` | Backend not running | `cd backend && go run ./cmd/server` |
| `MIMO_API_KEY is required` | Missing API key | Set `MIMO_API_KEY` env var |
| `Auto-login failed` | No `local` user | Create a user in the Web UI |
| `MiMo API error (HTTP 401)` | Invalid key | Check your `MIMO_API_KEY` |
| `no executable pending node` | All nodes completed | Use a fresh workflow |

## Architecture

```
┌──────────────┐     MCP/CLI      ┌──────────────────┐
│  MiMo Model  │◄────────────────│ external-agent-  │
│  (External)  │   HTTP API       │ mock (mimo mode) │
└──────────────┘                  └────────┬─────────┘
                                           │ HTTP
                                    ┌──────▼──────┐
                                    │  Workbench  │
                                    │  External   │
                                    │  Control    │
                                    │  API        │
                                    └──────┬──────┘
                                           │
                                    ┌──────▼──────┐
                                    │  Workbench  │
                                    │  Web Canvas │
                                    │  (Harness)  │
                                    └─────────────┘
```

The MiMo model acts as an external executor. The Workbench Web canvas remains the visual Harness that owns state, context, contracts, execution logs, delivery, and artifacts.
