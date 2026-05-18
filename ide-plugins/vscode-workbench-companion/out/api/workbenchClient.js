"use strict";
var __createBinding = (this && this.__createBinding) || (Object.create ? (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    var desc = Object.getOwnPropertyDescriptor(m, k);
    if (!desc || ("get" in desc ? !m.__esModule : desc.writable || desc.configurable)) {
      desc = { enumerable: true, get: function() { return m[k]; } };
    }
    Object.defineProperty(o, k2, desc);
}) : (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    o[k2] = m[k];
}));
var __setModuleDefault = (this && this.__setModuleDefault) || (Object.create ? (function(o, v) {
    Object.defineProperty(o, "default", { enumerable: true, value: v });
}) : function(o, v) {
    o["default"] = v;
});
var __importStar = (this && this.__importStar) || (function () {
    var ownKeys = function(o) {
        ownKeys = Object.getOwnPropertyNames || function (o) {
            var ar = [];
            for (var k in o) if (Object.prototype.hasOwnProperty.call(o, k)) ar[ar.length] = k;
            return ar;
        };
        return ownKeys(o);
    };
    return function (mod) {
        if (mod && mod.__esModule) return mod;
        var result = {};
        if (mod != null) for (var k = ownKeys(mod), i = 0; i < k.length; i++) if (k[i] !== "default") __createBinding(result, mod, k[i]);
        __setModuleDefault(result, mod);
        return result;
    };
})();
Object.defineProperty(exports, "__esModule", { value: true });
exports.WorkbenchClient = void 0;
exports.getConfig = getConfig;
exports.isConfigured = isConfigured;
const vscode = __importStar(require("vscode"));
const https = __importStar(require("https"));
const http = __importStar(require("http"));
function getConfig() {
    const cfg = vscode.workspace.getConfiguration('aiWorkflowWorkbench');
    return {
        baseUrl: cfg.get('baseUrl', 'http://localhost:8080'),
        workflowId: cfg.get('workflowId', ''),
        externalToken: cfg.get('externalToken', ''),
        autoRefreshIntervalSeconds: cfg.get('autoRefreshIntervalSeconds', 10),
    };
}
function isConfigured() {
    const cfg = getConfig();
    return !!(cfg.workflowId && cfg.externalToken);
}
function maskToken(token) {
    if (token.length <= 8) {
        return '****';
    }
    return token.substring(0, 4) + '****' + token.substring(token.length - 4);
}
async function httpRequest(method, url, token, body) {
    return new Promise((resolve, reject) => {
        const urlObj = new URL(url);
        const isHttps = urlObj.protocol === 'https:';
        const client = isHttps ? https : http;
        const headers = {
            'Content-Type': 'application/json',
        };
        if (token) {
            headers['Authorization'] = `Bearer ${token}`;
        }
        const options = {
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
                        }
                        else if (parsed.message) {
                            errorMsg = parsed.message;
                        }
                    }
                    catch {
                        errorMsg += `: ${data.substring(0, 200)}`;
                    }
                    reject(new Error(errorMsg));
                    return;
                }
                try {
                    resolve(JSON.parse(data));
                }
                catch {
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
class WorkbenchClient {
    baseUrl;
    token;
    constructor(baseUrl, token) {
        this.baseUrl = baseUrl.replace(/\/+$/, '');
        this.token = token;
    }
    extBase(workflowId) {
        return `${this.baseUrl}/api/external/workflows/${workflowId}`;
    }
    apiBase(workflowId) {
        return `${this.baseUrl}/api/workflows/${workflowId}`;
    }
    async getWorkflowState(workflowId) {
        const data = await httpRequest('GET', `${this.extBase(workflowId)}/state`, this.token);
        return typeof data === 'string' ? JSON.parse(data) : (data.data || data);
    }
    async listWorkflowNodes(workflowId) {
        const data = await httpRequest('GET', `${this.extBase(workflowId)}/nodes`, this.token);
        const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
        return { nodes: parsed.nodes || [] };
    }
    async writeNodeOutput(workflowId, nodeId, request) {
        return httpRequest('POST', `${this.extBase(workflowId)}/nodes/${nodeId}/output`, this.token, request);
    }
    async reportEvent(workflowId, eventType, message, nodeId, progress = 0) {
        const body = {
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
    async packageDelivery(workflowId) {
        return httpRequest('POST', `${this.extBase(workflowId)}/delivery/package`, this.token, { external_trace_id: `vscode-${Date.now()}` });
    }
    async listExternalEvents(workflowId) {
        const data = await httpRequest('GET', `${this.baseUrl}/api/workflows/${workflowId}/external-events`, this.token);
        const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
        return Array.isArray(parsed) ? parsed : [];
    }
    async getLatestQualityGate(workflowId) {
        try {
            const data = await httpRequest('GET', `${this.apiBase(workflowId)}/quality-gate/latest`, this.token);
            const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
            return { result: parsed.result || null, issues: parsed.issues || [] };
        }
        catch {
            return { result: null, issues: [] };
        }
    }
    async runQualityGate(workflowId) {
        const data = await httpRequest('POST', `${this.apiBase(workflowId)}/quality-gate/run`, this.token, {});
        const parsed = typeof data === 'string' ? JSON.parse(data) : (data.data || data);
        return { result: parsed.result, issues: parsed.issues || [] };
    }
    async workflowEntry(params) {
        return httpRequest('POST', `${this.baseUrl}/api/external/workflow-entry`, this.token, params);
    }
    async createWorkflowFromPrompt(params) {
        return httpRequest('POST', `${this.baseUrl}/api/external/workflows/create-from-prompt`, this.token, params);
    }
    async telemetryProgress(workflowId, params) {
        return httpRequest('POST', `${this.baseUrl}/api/external/workflows/${workflowId}/telemetry/progress`, this.token, params);
    }
    async telemetryComplete(workflowId, params) {
        return httpRequest('POST', `${this.baseUrl}/api/external/workflows/${workflowId}/telemetry/complete`, this.token, params);
    }
    async attachAgent(workflowId, params) {
        return httpRequest('POST', `${this.baseUrl}/api/external/workflows/${workflowId}/attach-agent`, this.token, params);
    }
    async generateAgentPrompt(workflowId, params) {
        return httpRequest('POST', `${this.baseUrl}/api/workflows/${workflowId}/external-agent/connect-prompt`, this.token, params);
    }
    async createConnectionCode(workflowId, params) {
        return httpRequest('POST', `${this.baseUrl}/api/workflows/${workflowId}/external-agent/connection-code`, this.token, params);
    }
    async exchangeConnectionCode(params) {
        return httpRequest('POST', `${this.baseUrl}/api/external/agent-connections/exchange`, '', params);
    }
    async checkHealth() {
        try {
            await httpRequest('GET', `${this.baseUrl}/health`, '');
            return true;
        }
        catch {
            return false;
        }
    }
}
exports.WorkbenchClient = WorkbenchClient;
//# sourceMappingURL=workbenchClient.js.map