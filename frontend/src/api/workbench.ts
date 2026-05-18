import { http, unwrap } from './http'
import axios from 'axios'
import type { DeleteNodeResponse, DeliveryInfo, ExecutionLog, ExternalEvent, ModelProvider, NodeInputsResponse, PromptTemplate, Workflow, WorkflowDetail, WorkflowEdge, WorkflowNode, WorkflowSuggestion } from '../types'

const authHttp = axios.create({ timeout: 15000 })

export const api = {
  login: (payload: any) => authHttp.post('/auth/login', payload).then(r => r.data.data),
  register: (payload: any) => authHttp.post('/auth/register', payload).then(r => r.data.data),
  me: () => unwrap<any>(http.get('/me')),
  workflows: () => unwrap<Workflow[]>(http.get('/workflows')),
  workflow: (id: number) => unwrap<WorkflowDetail>(http.get(`/workflows/${id}`)),
  analyze: (payload: { original_requirement: string; model_provider_id: number }) => unwrap<WorkflowDetail>(http.post('/workflows/analyze', payload)),
  deleteWorkflow: (id: number) => unwrap(http.delete(`/workflows/${id}`)),
  runWorkflow: (id: number) => unwrap(http.post(`/workflows/${id}/run`)),
  cancelWorkflow: (id: number) => unwrap<{ canceled: boolean }>(http.post(`/workflows/${id}/cancel`)),
  exportWorkflow: (id: number, format = 'markdown') => http.get(`/workflows/${id}/export?format=${format}`, { responseType: 'text' }),
  suggestNextAction: (id: number, selectedNodeId?: number) => unwrap<WorkflowSuggestion>(http.post(`/workflows/${id}/suggest-next-action`, { selected_node_id: selectedNodeId || 0 })),
  displaySummary: (id: number) => unwrap<any>(http.get(`/workflows/${id}/display-summary`)),
  setDisplayMode: (id: number, payload: { display_mode?: string; delivery_open_mode?: string; result_preview_mode?: string }) => unwrap<any>(http.post(`/workflows/${id}/display-mode`, payload)),
  artifactTree: (id: number) => unwrap<any>(http.get(`/workflows/${id}/artifact-tree`)),
  mediaPreview: (id: number) => unwrap<any>(http.get(`/workflows/${id}/media-preview`)),
  updateNode: (workflowId: number, nodeId: number, payload: Partial<WorkflowNode>) => unwrap<WorkflowNode>(http.put(`/workflows/${workflowId}/nodes/${nodeId}`, payload)),
  updatePosition: (workflowId: number, nodeId: number, x: number, y: number) => unwrap(http.put(`/workflows/${workflowId}/nodes/${nodeId}/position`, { x_position: x, y_position: y })),
  runNode: (workflowId: number, nodeId: number) => unwrap<WorkflowNode>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/run`)),
  skipNode: (workflowId: number, nodeId: number) => unwrap<WorkflowNode>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/skip`)),
  decomposeNode: (workflowId: number, nodeId: number) => unwrap<WorkflowNode[]>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/decompose`)),

  // Node deletion
  deleteNode: (workflowId: number, nodeId: number, payload: { delete_mode?: string; reason?: string; force?: boolean }) => unwrap<DeleteNodeResponse>(http.delete(`/workflows/${workflowId}/nodes/${nodeId}`, { data: payload })),

  // Node inputs
  listNodeInputs: (workflowId: number, nodeId: number) => unwrap<NodeInputsResponse>(http.get(`/workflows/${workflowId}/nodes/${nodeId}/inputs`)),

  // Edge CRUD
  listEdges: (workflowId: number) => unwrap<WorkflowEdge[]>(http.get(`/workflows/${workflowId}/edges`)),
  createEdge: (workflowId: number, payload: { source_node_id: number; target_node_id: number; edge_type?: string; required?: boolean; data_mapping?: any }) => unwrap<WorkflowEdge>(http.post(`/workflows/${workflowId}/edges`, payload)),
  getEdge: (workflowId: number, edgeId: number) => unwrap<WorkflowEdge>(http.get(`/workflows/${workflowId}/edges/${edgeId}`)),
  updateEdge: (workflowId: number, edgeId: number, payload: any) => unwrap<WorkflowEdge>(http.patch(`/workflows/${workflowId}/edges/${edgeId}`, payload)),
  deleteEdge: (workflowId: number, edgeId: number) => unwrap<{ deleted_edge_id: number }>(http.delete(`/workflows/${workflowId}/edges/${edgeId}`)),

  providers: () => unwrap<ModelProvider[]>(http.get('/model-providers')),
  createProvider: (payload: any) => unwrap<ModelProvider>(http.post('/model-providers', payload)),
  updateProvider: (id: number, payload: any) => unwrap<ModelProvider>(http.put(`/model-providers/${id}`, payload)),
  deleteProvider: (id: number) => unwrap(http.delete(`/model-providers/${id}`)),
  testProvider: (id: number) => unwrap(http.post(`/model-providers/${id}/test`)),
  generateConfig: (id: number, tool: string) => unwrap<{ config: string }>(http.post(`/model-providers/${id}/generate-config`, { tool })),
  logs: (workflowId?: number) => unwrap<ExecutionLog[]>(http.get('/execution-logs', { params: { workflow_id: workflowId || undefined } })),
  nodeLogs: (workflowId: number, nodeId: number) => unwrap<ExecutionLog[]>(http.get(`/workflows/${workflowId}/nodes/${nodeId}/execution-logs`)),
  templates: () => unwrap<PromptTemplate[]>(http.get('/prompt-templates')),
  createTemplate: (payload: Partial<PromptTemplate>) => unwrap<PromptTemplate>(http.post('/prompt-templates', payload)),
  updateTemplate: (id: number, payload: Partial<PromptTemplate>) => unwrap<PromptTemplate>(http.put(`/prompt-templates/${id}`, payload)),
  deleteTemplate: (id: number) => unwrap(http.delete(`/prompt-templates/${id}`)),
  estimateToken: (payload: { model?: string; messages: any[]; task_type?: string }) => unwrap<{ input_tokens: number; output_token_range: [number, number]; total_token_range: [number, number]; estimated_cost: number | null }>(http.post('/token/estimate', payload)),
  artifacts: (workflowId?: number) => unwrap<any[]>(http.get('/artifacts', { params: { workflow_id: workflowId || undefined } })),
  artifact: (id: number) => unwrap<any>(http.get(`/artifacts/${id}`)),
  deleteArtifact: (id: number) => unwrap(http.delete(`/artifacts/${id}`)),
  workflowTemplates: () => unwrap<any[]>(http.get('/templates')),
  workflowTemplate: (id: number) => unwrap<any>(http.get(`/templates/${id}`)),
  importTemplate: (id: number, demoMode = false) => unwrap<any>(http.post(`/templates/${id}/import`, { demo_mode: demoMode })),
  saveAsTemplate: (workflowId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/save-as-template`)),
  deleteWorkflowTemplate: (id: number) => unwrap<any>(http.delete(`/templates/${id}`)),
  adminStats: () => unwrap<any>(http.get('/admin/stats')),

  // New Orchestrator & Context APIs
  contexts: (workflowId: number) => unwrap<any[]>(http.get(`/workflows/${workflowId}/contexts`)),
  saveContext: (workflowId: number, payload: any) => unwrap<any>(http.post(`/workflows/${workflowId}/contexts`, payload)),
  updateContext: (workflowId: number, contextId: number, payload: any) => unwrap<any>(http.put(`/workflows/${workflowId}/contexts/${contextId}`, payload)),
  lockContext: (workflowId: number, contextId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/contexts/${contextId}/lock`)),
  unlockContext: (workflowId: number, contextId: number, reason: string) => unwrap<any>(http.post(`/workflows/${workflowId}/contexts/${contextId}/unlock`, { reason })),
  contracts: (workflowId: number) => unwrap<any[]>(http.get(`/workflows/${workflowId}/contracts`)),
  checkContracts: (workflowId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/contracts/check`)),
  orchestratorPlan: (workflowId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/orchestrator/plan`)),
  orchestratorRunNode: (workflowId: number, nodeId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/orchestrator-run`)),
  orchestratorDecisions: (workflowId: number) => unwrap<any[]>(http.get(`/workflows/${workflowId}/orchestrator-decisions`)),
  agentState: (workflowId: number) => unwrap<any>(http.get(`/workflows/${workflowId}/agent-state`)),
  updateOrchestratorConfig: (workflowId: number, payload: any) => unwrap<Workflow>(http.put(`/workflows/${workflowId}/orchestrator-config`, payload)),
  enableExternalControl: (workflowId: number, payload: any) => unwrap<{ token: string; expires_at: string; api_base: string; read_only: boolean; scopes: string[] }>(http.post(`/workflows/${workflowId}/external-control/enable`, payload)),
  revokeExternalControl: (workflowId: number) => unwrap<{ revoked: boolean }>(http.post(`/workflows/${workflowId}/external-control/revoke`)),
  externalEvents: (workflowId: number) => unwrap<ExternalEvent[]>(http.get(`/workflows/${workflowId}/external-events`)),
  workflowArtifacts: (workflowId: number) => unwrap<DeliveryInfo>(http.get(`/workflows/${workflowId}/artifacts`)),

  // Version History APIs
  listNodeOutputVersions: (workflowId: number, nodeId: number) => unwrap<any[]>(http.get(`/workflows/${workflowId}/nodes/${nodeId}/output-versions`)),
  rollbackNodeOutput: (workflowId: number, nodeId: number, versionId: number, payload?: any) => unwrap<any>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/output-versions/${versionId}/rollback`, payload || {})),
  listArtifactVersions: (artifactId: number) => unwrap<any[]>(http.get(`/artifacts/${artifactId}/versions`)),
  rollbackArtifact: (artifactId: number, versionId: number, payload?: any) => unwrap<any>(http.post(`/artifacts/${artifactId}/versions/${versionId}/rollback`, payload || {})),

  // Quality Gate APIs
  runQualityGate: (workflowId: number) => unwrap<{ result: any; issues: any[] }>(http.post(`/workflows/${workflowId}/quality-gate/run`)),
  getLatestQualityGate: (workflowId: number) => unwrap<{ result: any; issues: any[] }>(http.get(`/workflows/${workflowId}/quality-gate/latest`)),
  getQualityGateIssues: (workflowId: number) => unwrap<{ issues: any[] }>(http.get(`/workflows/${workflowId}/quality-gate/issues`)),
  forceQualityGate: (workflowId: number, payload: { result_id?: number; reason: string }) => unwrap<{ force_passed: boolean }>(http.post(`/workflows/${workflowId}/quality-gate/force`, payload)),

  // Progressive Disclosure APIs
  minimalContext: (workflowId: number, nodeId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/context/minimal`)),
  requestContext: (workflowId: number, nodeId: number, payload: any) => unwrap<any>(http.post(`/workflows/${workflowId}/nodes/${nodeId}/context/request`, payload)),
  disclosureLogs: (workflowId: number, nodeId: number) => unwrap<any[]>(http.get(`/workflows/${workflowId}/nodes/${nodeId}/context/disclosures`)),
  contextRequests: (workflowId: number) => unwrap<any[]>(http.get(`/workflows/${workflowId}/context-requests`)),
  approveRequest: (workflowId: number, requestId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/context-requests/${requestId}/approve`)),
  rejectRequest: (workflowId: number, requestId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/context-requests/${requestId}/reject`)),
  orchestratorRunWorkflow: (workflowId: number) => unwrap<any>(http.post(`/workflows/${workflowId}/orchestrator-run`)),

  // Model Plunger Proxy APIs
  mpHealth: () => unwrap<any>(http.get('/model-plunger/health')),
  mpProviders: () => unwrap<any[]>(http.get('/model-plunger/providers')),
  mpModels: (providerId: string) => unwrap<any[]>(http.get(`/model-plunger/providers/${providerId}/models`)),
  mpTest: (providerId: string, payload: any) => unwrap<any>(http.post(`/model-plunger/providers/${providerId}/test`, payload)),
  mpSelectModel: (payload: any) => unwrap<any>(http.post('/model-plunger/models/select', payload)),
  mpChat: (payload: any) => unwrap<any>(http.post('/model-plunger/chat/completions', payload)),
  mpGenerateConfig: (payload: any) => unwrap<any>(http.post('/model-plunger/config/generate', payload)),
  mpLogs: (params?: any) => unwrap<any[]>(http.get('/model-plunger/model-call-logs', { params })),

  // Agent Connection APIs
  generateConnectPrompt: (workflowId: number, payload: any) => unwrap<any>(http.post(`/workflows/${workflowId}/external-agent/connect-prompt`, payload)),
  createConnectionCode: (workflowId: number, payload: any) => unwrap<any>(http.post(`/workflows/${workflowId}/external-agent/connection-code`, payload)),
  exchangeConnectionCode: (payload: { connection_code: string; agent_name?: string; agent_source?: string }) => unwrap<any>(http.post('/external/agent-connections/exchange', payload)),
}
