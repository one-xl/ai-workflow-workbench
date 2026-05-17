package model

import "time"

const LocalUserID uint = 1

type User struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	Username          string    `json:"username" gorm:"size:80;not null;uniqueIndex"`
	PasswordEncrypted string    `json:"-" gorm:"type:text"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type ModelProvider struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          uint      `json:"user_id" gorm:"index"`
	Name            string    `json:"name" gorm:"size:120;not null"`
	ProviderType    string    `json:"provider_type" gorm:"size:60;not null"`
	BaseURL         string    `json:"base_url" gorm:"size:255;not null"`
	APIKeyEncrypted string    `json:"-" gorm:"column:api_key_encrypted;type:text"`
	DefaultModel    string    `json:"default_model" gorm:"size:120;not null"`
	EndpointPath    string    `json:"endpoint_path" gorm:"size:120;default:/v1/chat/completions"`
	IsActive        bool      `json:"is_active" gorm:"default:true"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Workflow struct {
	ID                                uint       `json:"id" gorm:"primaryKey"`
	UserID                            uint       `json:"user_id" gorm:"index"`
	Title                             string     `json:"title" gorm:"size:200;not null"`
	Description                       string     `json:"description" gorm:"type:text"`
	OriginalRequirement               string     `json:"original_requirement" gorm:"type:text"`
	Status                            string     `json:"status" gorm:"size:40;index"`
	Progress                          int        `json:"progress"`
	ModelProviderID                   *uint      `json:"model_provider_id"`
	OrchestratorProviderID            string     `json:"orchestrator_provider_id" gorm:"size:120"`
	OrchestratorModelItemID           string     `json:"orchestrator_model_item_id" gorm:"size:120"`
	OrchestratorModel                 string     `json:"orchestrator_model" gorm:"size:120"`
	OrchestratorAgentLabel            string     `json:"orchestrator_agent_label" gorm:"size:120"`
	OrchestratorMode                  string     `json:"orchestrator_mode" gorm:"size:40;default:internal;index"`
	ExecutorMode                      string     `json:"executor_mode" gorm:"size:40;default:internal;index"`
	ControlMode                       string     `json:"control_mode" gorm:"size:60;default:web_internal;index"`
	ExternalOrchestratorName          string     `json:"external_orchestrator_name" gorm:"size:120"`
	ExternalOrchestratorSource        string     `json:"external_orchestrator_source" gorm:"size:80;index"`
	ExternalSessionID                 string     `json:"external_session_id" gorm:"size:160;index"`
	ExternalTraceID                   string     `json:"external_trace_id" gorm:"size:160;index"`
	AllowExternalControl              bool       `json:"allow_external_control" gorm:"default:false"`
	AllowExternalNodeOutput           bool       `json:"allow_external_node_output" gorm:"default:false"`
	AllowExternalDeliveryTrigger      bool       `json:"allow_external_delivery_trigger" gorm:"default:false"`
	AllowExternalSelfOptimization     bool       `json:"allow_external_self_optimization" gorm:"default:false"`
	DeliveryType                      string     `json:"delivery_type" gorm:"size:80"`
	DeliveryStatus                    string     `json:"delivery_status" gorm:"size:80;default:not_started;index"`
	ExternalControlTokenHash          string     `json:"-" gorm:"type:text"`
	ExternalControlScopes             string     `json:"external_control_scopes" gorm:"type:text"`
	ExternalControlEnabled            bool       `json:"external_control_enabled" gorm:"default:false;index"`
	ExternalControlExpiresAt          *time.Time `json:"external_control_expires_at"`
	ExternalControlReadOnly           bool       `json:"external_control_read_only" gorm:"default:true"`
	AllowExternalContractModification bool       `json:"allow_external_contract_modification" gorm:"default:false"`
	CreatedAt                         time.Time  `json:"created_at"`
	UpdatedAt                         time.Time  `json:"updated_at"`
}

type WorkflowNode struct {
	ID                      uint      `json:"id" gorm:"primaryKey"`
	WorkflowID              uint      `json:"workflow_id" gorm:"index"`
	ParentNodeID            *uint     `json:"parent_node_id" gorm:"index"`
	Title                   string    `json:"title" gorm:"size:200;not null"`
	Description             string    `json:"description" gorm:"type:text"`
	NodeType                string    `json:"node_type" gorm:"size:80;index"`
	Level                   int       `json:"level"`
	Status                  string    `json:"status" gorm:"size:40;index"`
	Prompt                  string    `json:"prompt" gorm:"type:text"`
	Input                   string    `json:"input" gorm:"type:text"`
	Output                  string    `json:"output" gorm:"type:text"`
	DemoOutput              string    `json:"demo_output" gorm:"type:text"`
	OutputSummary           string    `json:"output_summary" gorm:"type:text"`
	ContextDigest           string    `json:"context_digest" gorm:"type:text"`
	ContractCheckStatus     string    `json:"contract_check_status" gorm:"size:40;default:not_checked"`
	ContractCheckResultJSON string    `json:"contract_check_result_json" gorm:"type:text"`
	XPosition               float64   `json:"x_position"`
	YPosition               float64   `json:"y_position"`
	OrderIndex              int       `json:"order_index"`
	EstimatedTokens         int       `json:"estimated_tokens"`
	MaxOnceSolvable         bool      `json:"max_once_solvable"`
	PreferredProviderID     string    `json:"preferred_provider_id" gorm:"size:120"`
	PreferredModelItemID    string    `json:"preferred_model_item_id" gorm:"size:120"`
	ActualProviderID        string    `json:"actual_provider_id" gorm:"size:120"`
	ActualModelItemID       string    `json:"actual_model_item_id" gorm:"size:120"`
	ActualModel             string    `json:"actual_model" gorm:"size:120"`
	ModelSelectionReason    string    `json:"model_selection_reason" gorm:"type:text"`
	ModelCapabilityRequired string    `json:"model_capability_required" gorm:"size:255"`
	OrchestratorAgentLabel  string    `json:"orchestrator_agent_label" gorm:"size:120"`
	ExecutorType            string    `json:"executor_type" gorm:"size:80;default:internal_llm;index"`
	ExecutorSource          string    `json:"executor_source" gorm:"size:80;index"`
	ExternalExecutorName    string    `json:"external_executor_name" gorm:"size:120"`
	ExternalTaskID          string    `json:"external_task_id" gorm:"size:160;index"`
	ExternalTraceID         string    `json:"external_trace_id" gorm:"size:160;index"`
	GeneratedBy             string    `json:"generated_by" gorm:"size:120;index"`
	OutputOrigin            string    `json:"output_origin" gorm:"size:80;index"`
	OutputValidationStatus  string    `json:"output_validation_status" gorm:"size:80;default:not_checked;index"`
	ArtifactType            string    `json:"artifact_type" gorm:"size:80;index"`
	ExpectedDeliveryType    string    `json:"expected_delivery_type" gorm:"size:80;index"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type WorkflowEdge struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	WorkflowID   uint      `json:"workflow_id" gorm:"index"`
	SourceNodeID uint      `json:"source_node_id" gorm:"index"`
	TargetNodeID uint      `json:"target_node_id" gorm:"index"`
	EdgeType     string    `json:"edge_type" gorm:"size:50;default:dependency"`
	CreatedAt    time.Time `json:"created_at"`
}

type ExecutionLog struct {
	ID                    uint      `json:"id" gorm:"primaryKey"`
	WorkflowID            uint      `json:"workflow_id" gorm:"index"`
	NodeID                *uint     `json:"node_id" gorm:"index"`
	ModelProviderID       *uint     `json:"model_provider_id"`
	RequestPayload        string    `json:"request_payload" gorm:"type:text"`
	ResponsePayload       string    `json:"response_payload" gorm:"type:text"`
	Status                string    `json:"status" gorm:"size:40;index"`
	ErrorMessage          string    `json:"error_message" gorm:"type:text"`
	TokenUsage            int       `json:"token_usage"`
	DurationMS            int64     `json:"duration_ms"`
	Source                string    `json:"source" gorm:"size:40;index"`
	ProviderID            string    `json:"provider_id" gorm:"size:120"`
	ModelItemID           string    `json:"model_item_id" gorm:"size:120"`
	Model                 string    `json:"model" gorm:"size:120"`
	LatencyMS             int64     `json:"latency_ms"`
	InputTokens           int       `json:"input_tokens"`
	OutputTokens          int       `json:"output_tokens"`
	TotalTokens           int       `json:"total_tokens"`
	StandardizedErrorJSON string    `json:"standardized_error_json" gorm:"type:text"`
	Diagnosis             string    `json:"diagnosis" gorm:"type:text"`
	CreatedAt             time.Time `json:"created_at"`
}

type PromptTemplate struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"index"`
	Name      string    `json:"name" gorm:"size:120;not null"`
	Scene     string    `json:"scene" gorm:"size:80;index"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	Version   string    `json:"version" gorm:"size:40;default:v1"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Artifact struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          uint      `json:"user_id" gorm:"index"`
	WorkflowID      uint      `json:"workflow_id" gorm:"index"`
	NodeID          *uint     `json:"node_id" gorm:"index"`
	Name            string    `json:"name" gorm:"size:200;not null"`
	ArtifactType    string    `json:"artifact_type" gorm:"size:80;index"` // code_file, code_patch, code_zip, readme, api_doc, database_design, deployment_doc, test_case, image, video, prompt, negative_prompt, shot_prompt, storyboard, video_script, voiceover, document, markdown, json, pdf
	Content         string    `json:"content" gorm:"type:text"`
	ContentJSON     string    `json:"content_json" gorm:"type:text"`
	Format          string    `json:"format" gorm:"size:40"` // markdown, python, javascript, json, plain, go, diff
	Source          string    `json:"source" gorm:"size:80;index"`
	GeneratedBy     string    `json:"generated_by" gorm:"size:120;index"`
	ExecutorType    string    `json:"executor_type" gorm:"size:80;index"`
	PreviewURL      string    `json:"preview_url" gorm:"size:500"`
	DownloadURL     string    `json:"download_url" gorm:"size:500"`
	ExternalTraceID string    `json:"external_trace_id" gorm:"size:160;index"`
	ValidationStatus string   `json:"validation_status" gorm:"size:40;default:not_checked"`
	CreatedAt       time.Time `json:"created_at"`
}

type ExternalEvent struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	WorkflowID      uint      `json:"workflow_id" gorm:"index"`
	NodeID          *uint     `json:"node_id" gorm:"index"`
	EventType       string    `json:"event_type" gorm:"size:80;index"`
	Message         string    `json:"message" gorm:"type:text"`
	Progress        int       `json:"progress"`
	ExternalTraceID string    `json:"external_trace_id" gorm:"size:160;index"`
	ExternalSource  string    `json:"external_source" gorm:"size:80;index"`
	ExternalName    string    `json:"external_name" gorm:"size:120"`
	ExecutorType    string    `json:"executor_type" gorm:"size:80;index"`
	Severity        string    `json:"severity" gorm:"size:40;default:info;index"`
	PayloadJSON     string    `json:"payload_json" gorm:"type:text"`
	CreatedAt       time.Time `json:"created_at"`
}

// WorkflowTemplate is a built-in reusable workflow blueprint
type WorkflowTemplate struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserID      uint      `json:"user_id" gorm:"index"`
	Slug        string    `json:"slug" gorm:"size:80;index"` // Removed uniqueIndex to avoid collisions between users
	Title       string    `json:"title" gorm:"size:200;not null"`
	Description string    `json:"description" gorm:"type:text"`
	Category    string    `json:"category" gorm:"size:80;index"`
	Icon        string    `json:"icon" gorm:"size:40"`
	Difficulty  string    `json:"difficulty" gorm:"size:40"` // beginner, intermediate, advanced
	Tags        string    `json:"tags" gorm:"size:255"`
	IsBuiltIn   bool      `json:"is_built_in" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
}

type TemplateNode struct {
	ID              uint   `json:"id" gorm:"primaryKey"`
	TemplateID      uint   `json:"template_id" gorm:"index"`
	TempID          string `json:"temp_id" gorm:"size:40"`
	ParentTempID    string `json:"parent_temp_id" gorm:"size:40"`
	Title           string `json:"title" gorm:"size:200;not null"`
	Description     string `json:"description" gorm:"type:text"`
	NodeType        string `json:"node_type" gorm:"size:80"`
	Level           int    `json:"level"`
	Prompt          string `json:"prompt" gorm:"type:text"`
	Input           string `json:"input" gorm:"type:text"`
	DemoOutput      string `json:"demo_output" gorm:"type:text"` // pre-filled output for offline demo
	OrderIndex      int    `json:"order_index"`
	EstimatedTokens int    `json:"estimated_tokens"`
	MaxOnceSolvable bool   `json:"max_once_solvable"`
}

type TemplateEdge struct {
	ID           uint   `json:"id" gorm:"primaryKey"`
	TemplateID   uint   `json:"template_id" gorm:"index"`
	SourceTempID string `json:"source_temp_id" gorm:"size:40"`
	TargetTempID string `json:"target_temp_id" gorm:"size:40"`
	EdgeType     string `json:"edge_type" gorm:"size:50;default:dependency"`
}

type ProjectContext struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	WorkflowID      uint      `json:"workflow_id" gorm:"index"`
	ContextType     string    `json:"context_type" gorm:"size:80;index"`
	Scope           string    `json:"scope" gorm:"size:80;index"`
	Key             string    `json:"key" gorm:"size:120;index"`
	ValueJSON       string    `json:"value_json" gorm:"type:text"`
	IsLocked        bool      `json:"is_locked" gorm:"default:false"`
	Version         int       `json:"version" gorm:"default:1"`
	SourceNodeID    *uint     `json:"source_node_id" gorm:"index"`
	DisclosureLevel int       `json:"disclosure_level" gorm:"default:0"`
	Importance      int       `json:"importance" gorm:"default:5"`
	Tags            string    `json:"tags" gorm:"size:255"`
	Module          string    `json:"module" gorm:"size:120"`
	RelatedEntity   string    `json:"related_entity" gorm:"size:120"`
	Summary         string    `json:"summary" gorm:"type:text"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ContextReference struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	WorkflowID uint      `json:"workflow_id" gorm:"index"`
	NodeID     uint      `json:"node_id" gorm:"index"`
	ContextID  uint      `json:"context_id" gorm:"index"`
	Role       string    `json:"role" gorm:"size:80"` // required, optional, locked, generated, dependency
	CreatedAt  time.Time `json:"created_at"`
}

type ContractChange struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	WorkflowID   uint      `json:"workflow_id" gorm:"index"`
	ContextID    uint      `json:"context_id" gorm:"index"`
	OldValueJSON string    `json:"old_value_json" gorm:"type:text"`
	NewValueJSON string    `json:"new_value_json" gorm:"type:text"`
	Reason       string    `json:"reason" gorm:"type:text"`
	ChangedBy    string    `json:"changed_by" gorm:"size:120"`
	CreatedAt    time.Time `json:"created_at"`
}

type OrchestratorDecision struct {
	ID                      uint      `json:"id" gorm:"primaryKey"`
	WorkflowID              uint      `json:"workflow_id" gorm:"index"`
	NodeID                  *uint     `json:"node_id" gorm:"index"`
	DecisionType            string    `json:"decision_type" gorm:"size:80;index"` // run_node, need_more_context, contract_conflict, decompose_node, retry_node, skip_node, stop_workflow
	RequiredContextJSON     string    `json:"required_context_json" gorm:"type:text"`
	SelectedModelProviderID *uint     `json:"selected_model_provider_id"`
	ExecutionStrategy       string    `json:"execution_strategy" gorm:"type:text"`
	RisksJSON               string    `json:"risks_json" gorm:"type:text"`
	NextAction              string    `json:"next_action" gorm:"type:text"`
	Reason                  string    `json:"reason" gorm:"type:text"`
	RawResponse             string    `json:"raw_response" gorm:"type:text"`
	SelectedProviderID      string    `json:"selected_provider_id" gorm:"size:120"`
	SelectedModelItemID     string    `json:"selected_model_item_id" gorm:"size:120"`
	SelectedModel           string    `json:"selected_model" gorm:"size:120"`
	ModelSelectionReason    string    `json:"model_selection_reason" gorm:"type:text"`
	CreatedAt               time.Time `json:"created_at"`
}

type AgentState struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	WorkflowID    uint      `json:"workflow_id" gorm:"index"`
	CurrentNodeID *uint     `json:"current_node_id" gorm:"index"`
	StateJSON     string    `json:"state_json" gorm:"type:text"`
	Status        string    `json:"status" gorm:"size:80;index"` // idle, planning, running, waiting_user, failed, completed
	LastDecision  string    `json:"last_decision" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ContextDisclosureLog struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	WorkflowID       uint      `json:"workflow_id" gorm:"index"`
	NodeID           uint      `json:"node_id" gorm:"index"`
	ContextID        uint      `json:"context_id" gorm:"index"`
	DisclosureLevel  int       `json:"disclosure_level"`
	DisclosureReason string    `json:"disclosure_reason" gorm:"type:text"`
	RequestedBy      string    `json:"requested_by" gorm:"size:80"` // system, orchestrator, user, contract_checker
	CreatedAt        time.Time `json:"created_at"`
}

type NodeOutputVersion struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	WorkflowID     uint      `json:"workflow_id" gorm:"index"`
	NodeID         uint      `json:"node_id" gorm:"index"`
	Version        int       `json:"version" gorm:"index"`
	Output         string    `json:"output" gorm:"type:text"`
	OutputSummary  string    `json:"output_summary" gorm:"type:text"`
	ContextDigest  string    `json:"context_digest" gorm:"type:text"`
	ExecutorType   string    `json:"executor_type" gorm:"size:80"`
	GeneratedBy    string    `json:"generated_by" gorm:"size:120"`
	OutputOrigin   string    `json:"output_origin" gorm:"size:80"`
	ExternalTraceID string  `json:"external_trace_id" gorm:"size:160"`
	RestoredFrom   *uint     `json:"restored_from" gorm:"index"`
	RestoreReason  string    `json:"restore_reason" gorm:"type:text"`
	CreatedAt      time.Time `json:"created_at"`
}

type ArtifactVersion struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	WorkflowID      uint      `json:"workflow_id" gorm:"index"`
	ArtifactID      uint      `json:"artifact_id" gorm:"index"`
	NodeID          *uint     `json:"node_id" gorm:"index"`
	Version         int       `json:"version" gorm:"index"`
	Name            string    `json:"name" gorm:"size:200"`
	ArtifactType    string    `json:"artifact_type" gorm:"size:80"`
	Content         string    `json:"content" gorm:"type:text"`
	ContentJSON     string    `json:"content_json" gorm:"type:text"`
	Format          string    `json:"format" gorm:"size:40"`
	Source          string    `json:"source" gorm:"size:80"`
	GeneratedBy     string    `json:"generated_by" gorm:"size:120"`
	ExecutorType    string    `json:"executor_type" gorm:"size:80"`
	PreviewURL      string    `json:"preview_url" gorm:"size:500"`
	DownloadURL     string    `json:"download_url" gorm:"size:500"`
	ExternalTraceID string    `json:"external_trace_id" gorm:"size:160"`
	ValidationStatus string   `json:"validation_status" gorm:"size:40"`
	RestoredFrom    *uint     `json:"restored_from" gorm:"index"`
	RestoreReason   string    `json:"restore_reason" gorm:"type:text"`
	CreatedAt       time.Time `json:"created_at"`
}

type QualityGateResult struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	WorkflowID    uint      `json:"workflow_id" gorm:"index"`
	Status        string    `json:"status" gorm:"size:40;index"` // pass, fail, force_passed
	IssueCount    int       `json:"issue_count"`
	ForceReason   string    `json:"force_reason" gorm:"type:text"`
	ForcedBy      string    `json:"forced_by" gorm:"size:120"`
	RanAt         time.Time `json:"ran_at"`
	ForceAt       *time.Time `json:"force_at"`
}

type QualityGateIssue struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	ResultID        uint      `json:"result_id" gorm:"index"`
	WorkflowID      uint      `json:"workflow_id" gorm:"index"`
	Category        string    `json:"category" gorm:"size:80;index"` // node_incomplete, contract_issue, dangerous_warning, no_artifact, blocking_issue, self_optimization_pending
	Severity        string    `json:"severity" gorm:"size:40;index"` // critical, high, medium, low, info
	Title           string    `json:"title" gorm:"size:200"`
	Description     string    `json:"description" gorm:"type:text"`
	NodeID          *uint     `json:"node_id" gorm:"index"`
	Resolved        bool      `json:"resolved" gorm:"default:false"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	ResolvedBy      string    `json:"resolved_by" gorm:"size:120"`
	CreatedAt       time.Time `json:"created_at"`
}

type ContextRequest struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	WorkflowID        uint      `json:"workflow_id" gorm:"index"`
	NodeID            uint      `json:"node_id" gorm:"index"`
	RequestType       string    `json:"request_type" gorm:"size:80"` // need_contract_detail, need_dependency_detail, etc.
	TargetLevel       int       `json:"target_level"`
	TargetContextType string    `json:"target_context_type" gorm:"size:80"`
	TargetModule      string    `json:"target_module" gorm:"size:120"`
	TargetKey         string    `json:"target_key" gorm:"size:120"`
	Reason            string    `json:"reason" gorm:"type:text"`
	Status            string    `json:"status" gorm:"size:40;default:pending"` // pending, approved, rejected, fulfilled
	RequestedBy       string    `json:"requested_by" gorm:"size:80;default:orchestrator;index"`
	ExternalTraceID   string    `json:"external_trace_id" gorm:"size:160;index"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
