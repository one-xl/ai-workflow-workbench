export interface ApiResponse<T> { code: number; message: string; data: T }
export interface Workflow {
  id: number
  title: string
  description: string
  original_requirement: string
  status: string
  progress: number
  model_provider_id?: number
  orchestrator_provider_id?: string
  orchestrator_model_item_id?: string
  orchestrator_model?: string
  orchestrator_agent_label?: string
  orchestrator_mode?: 'internal' | 'external' | 'manual'
  executor_mode?: 'internal' | 'external' | 'mixed' | 'manual'
  control_mode?: 'web_internal' | 'web_external_controlled' | 'ide_controlled' | 'mcp_controlled' | 'api_controlled' | 'manual'
  external_orchestrator_name?: string
  external_orchestrator_source?: string
  external_session_id?: string
  external_trace_id?: string
  allow_external_control?: boolean
  allow_external_node_output?: boolean
  allow_external_delivery_trigger?: boolean
  allow_external_self_optimization?: boolean
  delivery_type?: string
  delivery_status?: string
  display_mode?: 'auto' | 'status_overview' | 'full_canvas' | 'coding' | 'media' | 'document' | 'debug'
  agent_control_style?: 'telemetry' | 'executor' | 'orchestrator'
  delivery_open_mode?: 'download' | 'open_folder' | 'both' | 'none'
  local_workspace_path?: string
  external_workspace_path?: string
  result_preview_mode?: 'file_tree' | 'image_gallery' | 'video_player' | 'markdown_preview' | 'mixed'
  external_control_scopes?: string
  external_control_enabled?: boolean
  external_control_expires_at?: string
  external_control_read_only?: boolean
  created_at: string
  updated_at?: string
}
export interface WorkflowNode {
  id: number
  workflow_id: number
  parent_node_id?: number
  title: string
  description: string
  node_type: string
  level: number
  status: string
  prompt: string
  input: string
  output: string
  demo_output?: string
  output_summary?: string
  context_digest?: string
  contract_check_status?: string
  contract_check_result_json?: string
  x_position: number
  y_position: number
  order_index: number
  estimated_tokens: number
  max_once_solvable: boolean
  preferred_provider_id?: string
  preferred_model_item_id?: string
  actual_provider_id?: string
  actual_model_item_id?: string
  actual_model?: string
  model_selection_reason?: string
  model_capability_required?: string
  orchestrator_agent_label?: string
  executor_type?: string
  executor_source?: string
  external_executor_name?: string
  external_task_id?: string
  external_trace_id?: string
  generated_by?: string
  output_origin?: string
  output_validation_status?: string
  artifact_type?: string
  expected_delivery_type?: string
  input_dirty?: boolean
  dirty_reason?: string
  blocked_reason?: string
  deleted_at?: string
  disabled_at?: string
  delete_reason?: string
  updated_at?: string
}

export interface NodeInputSource {
  edge_id: number
  source_node_id: number
  source_title: string
  source_status: string
  edge_type: string
  required: boolean
  edge_status: string
  data_mapping_json?: string
}

export interface NodeInputSnapshot {
  id: number
  workflow_id: number
  node_id: number
  source_node_id: number
  edge_id: number
  input_type: string
  input_key: string
  input_summary: string
  created_at: string
}

export interface NodeInputsResponse {
  node_id: number
  input_dirty: boolean
  dirty_reason: string
  blocked_reason: string
  incoming_edges: NodeInputSource[]
  snapshots: NodeInputSnapshot[]
}

export interface DeleteNodeResponse {
  deleted_node_id: number
  affected_downstream_nodes: { node_id: number; title: string; effect: string }[]
  removed_edges: number[]
  warnings: string[]
}
export interface WorkflowEdge {
  id: number
  workflow_id: number
  source_node_id: number
  target_node_id: number
  edge_type: string
  data_mapping_json?: string
  required: boolean
  condition_json?: string
  status: string
  created_at: string
  updated_at?: string
}
export interface WorkflowDetail { workflow: Workflow; nodes: WorkflowNode[]; edges: WorkflowEdge[] }
export interface ModelProvider { id: number; name: string; provider_type: string; base_url: string; default_model: string; endpoint_path: string; is_active: boolean }
export interface ExecutionLog {
  id: number
  workflow_id: number
  node_id?: number
  model_provider_id?: number
  request_payload: string
  response_payload: string
  status: string
  error_message: string
  token_usage: number
  duration_ms: number
  source?: string
  provider_id?: string
  model_item_id?: string
  model?: string
  latency_ms?: number
  input_tokens?: number
  output_tokens?: number
  total_tokens?: number
  standardized_error_json?: string
  diagnosis?: string
  created_at: string
}
export interface PromptTemplate { id: number; name: string; scene: string; content: string; version: string }
export interface ExternalEvent {
  id: number
  workflow_id: number
  node_id?: number
  event_type: string
  message: string
  progress: number
  external_trace_id?: string
  external_source?: string
  external_name?: string
  executor_type?: string
  severity?: string
  payload_json?: string
  agent_name?: string
  created_at: string
}

export interface WorkflowSuggestionButton { label: string; action: string; target?: string }
export interface WorkflowSuggestion {
  suggested_action: string
  title: string
  reason: string
  primary_button?: WorkflowSuggestionButton
  secondary_buttons?: WorkflowSuggestionButton[]
  warnings?: string[]
}

export interface Artifact {
  id: number
  user_id: number
  workflow_id: number
  node_id?: number
  name: string
  artifact_type: string
  content: string
  content_json?: string
  format: string
  source: string
  generated_by?: string
  executor_type?: string
  preview_url?: string
  download_url?: string
  external_trace_id?: string
  validation_status?: string
  created_at: string
  node_title?: string
  node_status?: string
}

export interface DeliveryInfo {
  artifacts: Artifact[]
  delivery_type: string
  delivery_status: string
  total: number
}
