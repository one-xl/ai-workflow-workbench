import * as vscode from 'vscode';
import * as https from 'https';
import * as http from 'http';

export interface WorkbenchConfig {
  baseUrl: string;
  workflowId: string;
  externalToken: string;
  autoRefreshIntervalSeconds: number;
}

export function getConfig(): WorkbenchConfig {
  const cfg = vscode.workspace.getConfiguration('aiWorkflowWorkbench');
  return {
    baseUrl: cfg.get<string>('baseUrl', 'http://localhost:8080'),
    workflowId: cfg.get<string>('workflowId', ''),
    externalToken: cfg.get<string>('externalToken', ''),
    autoRefreshIntervalSeconds: cfg.get<number>('autoRefreshIntervalSeconds', 10),
  };
}

export function isConfigured(): boolean {
  const cfg = getConfig();
  return !!(cfg.workflowId && cfg.externalToken);
}

function maskToken(token: string): string {
  if (token.length <= 8) { return '****'; }
  return token.substring(0, 4) + '****' + token.substring(token.length - 4);
}

async function httpRequest(method: string, url: string, token: string, body?: any): Promise<any> {
  return new Promise((resolve, reject) => {
    const urlObj = new URL(url);
    const isHttps = urlObj.protocol === 'https:';
    const client = isHttps ? https : http;

    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    };
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const options: http.RequestOptions = {
      hostname: urlObj.hostname,
      port: urlObj.port || (isHttps ? 443 : 80),
      path: urlObj.pathname + urlObj.search,
      method,
      headers,
      timeout: 15000,
    };

    const req = client.request(options, (res) => {
      let data = '';
      res.on('data', (chunk) => { data += chunk; });
      res.on('end', () => {
        if (res.statusCode && res.statusCode >= 400) {
          let errorMsg = `HTTP ${res.statusCode}`;
          try {
            const parsed = JSON.parse(data);
            if (parsed.error === 'insufficient_scope') {
              errorMsg = `Scope 不足: 需要 ${parsed.required_scope}，当前 scopes: [${(parsed.current_scopes || []).join(', ')}]`;
            } else if (parsed.message) {
              errorMsg = parsed.message;
            }
          } catch {
            errorMsg += `: ${data.substring(0, 200)}`;
          }
          reject(new Error(errorMsg));
          return;
        }
        try {
          resolve(JSON.parse(data));
        } catch {
          resolve(data);
        }
      });
    });

    req.on('error', (err) => {
      reject(new Error(`Workbench 请求失败: ${err.message}`));
    });

    req.on('timeout', () => {
      req.destroy();
      reject(new Error('Workbench 请求超时'));
    });

    if (body) {
      req.write(JSON.stringify(body));
    }
    req.end();
  });
}

export interface WorkflowState {
  id: number;
  title: string;
  status: string;
  progress: number;
  control_mode: string;
  delivery_status: string;
  delivery_type: string;
  external_orchestrator_name: string;
  external_orchestrator_source: string;
  external_control_enabled: boolean;
  external_control_read_only: boolean;
}

export interface WorkflowNode {
  id: number;
  workflow_id: number;
  title: string;
  description: string;
  node_type: string;
  level: number;
  status: string;
  prompt: string;
  input: string;
  output: string;
  executor_type: string;
  contract_check_status: string;
  artifact_type: string;
  expected_delivery_type: string;
  order_index: number;
  parent_node_id: number | null;
}

export interface ExternalEvent {
  id: number;
  workflow_id: number;
  node_id: number | null;
  event_type: string;
  message: string;
  progress: number;
  external_trace_id: string;
  external_source: string;
  external_name: string;
  created_at: string;
}

export interface WriteOutputRequest {
  output: string;
  output_summary: string;
  context_digest: string;
  generated_by: string;
  executor_type: string;
  executor_source: string;
  external_executor_name: string;
  external_task_id: string;
  external_trace_id: string;
  artifacts: ArtifactPayload[];
}

export interface ArtifactPayload {
  artifact_type: string;
  title: string;
  content_text: string;
  content_json?: string;
  format?: string;
  preview_url?: string;
  download_url?: string;
}

export interface QualityGateResult {
  id: number;
  workflow_id: number;
  status: string;
  issue_count: number;
  ran_at: string;
}

export interface QualityGateIssue {
  id: number;
  result_id: number;
  workflow_id: number;
  category: string;
  severity: string;
  title: string;
  description: string;
  node_id: number | null;
  resolved: boolean;
  created_at: string;
}

export class WorkbenchClient {
  private baseUrl: string;
  private token: string;

  constructor(baseUrl: string, token: string) {
    this.baseUrl = baseUrl.replace(/\/+$/, '');
    this.token = token;
  }

  private extBase(workflowId: string): string {
    return `${this.baseUrl}/api/external/workflows/${workflowId}`;
  }

  private apiBase(workflowId: string): string {
    return `${this.baseUrl}/api/workflows/${workflowId}`;
  }

  async getWorkflowState(workflowId: string): Promise<WorkflowState> {
    const data = await httpRequest('GET', `${this.extBase(workflowId)}/state`, this.token);
    return typeof data === 'string' ? JSON.parse(data) : (data.data || data);
  }

  async listWorkflowNodes(workflowId: string): Promise<{ nodes: WorkflowNode[] }> {
    const data = await httpRequest('GET', `${this.extBase(workflowId)}/nodes`, this.token);
    const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
    return { nodes: parsed.nodes || [] };
  }

  async writeNodeOutput(workflowId: string, nodeId: string, request: WriteOutputRequest): Promise<any> {
    return httpRequest('POST', `${this.extBase(workflowId)}/nodes/${nodeId}/output`, this.token, request);
  }

  async reportEvent(workflowId: string, eventType: string, message: string, nodeId?: number, progress: number = 0): Promise<any> {
    const body: any = {
      event_type: eventType,
      message,
      progress,
      external_trace_id: `vscode-${Date.now()}`,
    };
    if (nodeId !== undefined) {
      body.node_id = nodeId;
    }
    return httpRequest('POST', `${this.extBase(workflowId)}/events`, this.token, body);
  }

  async packageDelivery(workflowId: string): Promise<any> {
    return httpRequest('POST', `${this.extBase(workflowId)}/delivery/package`, this.token, { external_trace_id: `vscode-${Date.now()}` });
  }

  async listExternalEvents(workflowId: string): Promise<ExternalEvent[]> {
    const data = await httpRequest('GET', `${this.baseUrl}/api/workflows/${workflowId}/external-events`, this.token);
    const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
    return Array.isArray(parsed) ? parsed : [];
  }

  async getLatestQualityGate(workflowId: string): Promise<{ result: QualityGateResult | null; issues: QualityGateIssue[] }> {
    try {
      const data = await httpRequest('GET', `${this.apiBase(workflowId)}/quality-gate/latest`, this.token);
      const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
      return { result: parsed.result || null, issues: parsed.issues || [] };
    } catch {
      return { result: null, issues: [] };
    }
  }

  async runQualityGate(workflowId: string): Promise<{ result: QualityGateResult; issues: QualityGateIssue[] }> {
    const data = await httpRequest('POST', `${this.apiBase(workflowId)}/quality-gate/run`, this.token, {});
    const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
    return { result: parsed.result, issues: parsed.issues || [] };
  }

  async workflowEntry(params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/external/workflow-entry`, this.token, params);
  }

  async createWorkflowFromPrompt(params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/external/workflows/create-from-prompt`, this.token, params);
  }

  async telemetryProgress(workflowId: string, params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/external/workflows/${workflowId}/telemetry/progress`, this.token, params);
  }

  async telemetryComplete(workflowId: string, params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/external/workflows/${workflowId}/telemetry/complete`, this.token, params);
  }

  async attachAgent(workflowId: string, params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/external/workflows/${workflowId}/attach-agent`, this.token, params);
  }

  async generateAgentPrompt(workflowId: string, params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/workflows/${workflowId}/external-agent/connect-prompt`, this.token, params);
  }

  async createConnectionCode(workflowId: string, params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/workflows/${workflowId}/external-agent/connection-code`, this.token, params);
  }

  async exchangeConnectionCode(params: any): Promise<any> {
    return httpRequest('POST', `${this.baseUrl}/api/external/agent-connections/exchange`, '', params);
  }

  async checkHealth(): Promise<boolean> {
    try {
      await httpRequest('GET', `${this.baseUrl}/health`, '');
      return true;
    } catch {
      return false;
    }
  }
}
