export interface WorkbenchConfig {
    baseUrl: string;
    workflowId: string;
    externalToken: string;
    autoRefreshIntervalSeconds: number;
}
export declare function getConfig(): WorkbenchConfig;
export declare function isConfigured(): boolean;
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
export declare class WorkbenchClient {
    private baseUrl;
    private token;
    constructor(baseUrl: string, token: string);
    private extBase;
    private apiBase;
    getWorkflowState(workflowId: string): Promise<WorkflowState>;
    listWorkflowNodes(workflowId: string): Promise<{
        nodes: WorkflowNode[];
    }>;
    writeNodeOutput(workflowId: string, nodeId: string, request: WriteOutputRequest): Promise<any>;
    reportEvent(workflowId: string, eventType: string, message: string, nodeId?: number, progress?: number): Promise<any>;
    packageDelivery(workflowId: string): Promise<any>;
    listExternalEvents(workflowId: string): Promise<ExternalEvent[]>;
    getLatestQualityGate(workflowId: string): Promise<{
        result: QualityGateResult | null;
        issues: QualityGateIssue[];
    }>;
    runQualityGate(workflowId: string): Promise<{
        result: QualityGateResult;
        issues: QualityGateIssue[];
    }>;
    workflowEntry(params: any): Promise<any>;
    createWorkflowFromPrompt(params: any): Promise<any>;
    telemetryProgress(workflowId: string, params: any): Promise<any>;
    telemetryComplete(workflowId: string, params: any): Promise<any>;
    attachAgent(workflowId: string, params: any): Promise<any>;
    generateAgentPrompt(workflowId: string, params: any): Promise<any>;
    createConnectionCode(workflowId: string, params: any): Promise<any>;
    exchangeConnectionCode(params: any): Promise<any>;
    checkHealth(): Promise<boolean>;
}
//# sourceMappingURL=workbenchClient.d.ts.map