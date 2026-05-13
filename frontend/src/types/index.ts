export interface ApiResponse<T> { code: number; message: string; data: T }
export interface Workflow { id: number; title: string; description: string; original_requirement: string; status: string; progress: number; model_provider_id?: number; created_at: string }
export interface WorkflowNode { id: number; workflow_id: number; parent_node_id?: number; title: string; description: string; node_type: string; level: number; status: string; prompt: string; input: string; output: string; x_position: number; y_position: number; order_index: number; estimated_tokens: number; max_once_solvable: boolean }
export interface WorkflowEdge { id: number; workflow_id: number; source_node_id: number; target_node_id: number; edge_type: string }
export interface WorkflowDetail { workflow: Workflow; nodes: WorkflowNode[]; edges: WorkflowEdge[] }
export interface ModelProvider { id: number; name: string; provider_type: string; base_url: string; default_model: string; endpoint_path: string; is_active: boolean }
export interface ExecutionLog { id: number; workflow_id: number; node_id?: number; model_provider_id?: number; request_payload: string; response_payload: string; status: string; error_message: string; token_usage: number; duration_ms: number; created_at: string }
export interface PromptTemplate { id: number; name: string; scene: string; content: string; version: string }

