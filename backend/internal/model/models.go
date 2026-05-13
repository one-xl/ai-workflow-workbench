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
	ID                  uint      `json:"id" gorm:"primaryKey"`
	UserID              uint      `json:"user_id" gorm:"index"`
	Title               string    `json:"title" gorm:"size:200;not null"`
	Description         string    `json:"description" gorm:"type:text"`
	OriginalRequirement string    `json:"original_requirement" gorm:"type:text"`
	Status              string    `json:"status" gorm:"size:40;index"`
	Progress            int       `json:"progress"`
	ModelProviderID     *uint     `json:"model_provider_id"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type WorkflowNode struct {
	ID                        uint      `json:"id" gorm:"primaryKey"`
	WorkflowID                uint      `json:"workflow_id" gorm:"index"`
	ParentNodeID              *uint     `json:"parent_node_id" gorm:"index"`
	Title                     string    `json:"title" gorm:"size:200;not null"`
	Description               string    `json:"description" gorm:"type:text"`
	NodeType                  string    `json:"node_type" gorm:"size:80;index"`
	Level                     int       `json:"level"`
	Status                    string    `json:"status" gorm:"size:40;index"`
	Prompt                    string    `json:"prompt" gorm:"type:text"`
	Input                     string    `json:"input" gorm:"type:text"`
	Output                    string    `json:"output" gorm:"type:text"`
	DemoOutput                string    `json:"demo_output" gorm:"type:text"`
	OutputSummary             string    `json:"output_summary" gorm:"type:text"`
	ContextDigest             string    `json:"context_digest" gorm:"type:text"`
	ContractCheckStatus       string    `json:"contract_check_status" gorm:"size:40;default:not_checked"`
	ContractCheckResultJSON   string    `json:"contract_check_result_json" gorm:"type:text"`
	XPosition                 float64   `json:"x_position"`
	YPosition                 float64   `json:"y_position"`
	OrderIndex                int       `json:"order_index"`
	EstimatedTokens           int       `json:"estimated_tokens"`
	MaxOnceSolvable           bool      `json:"max_once_solvable"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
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
	ID              uint      `json:"id" gorm:"primaryKey"`
	WorkflowID      uint      `json:"workflow_id" gorm:"index"`
	NodeID          *uint     `json:"node_id" gorm:"index"`
	ModelProviderID *uint     `json:"model_provider_id"`
	RequestPayload  string    `json:"request_payload" gorm:"type:text"`
	ResponsePayload string    `json:"response_payload" gorm:"type:text"`
	Status          string    `json:"status" gorm:"size:40;index"`
	ErrorMessage    string    `json:"error_message" gorm:"type:text"`
	TokenUsage      int       `json:"token_usage"`
	DurationMS      int64     `json:"duration_ms"`
	CreatedAt       time.Time `json:"created_at"`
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
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"user_id" gorm:"index"`
	WorkflowID   uint      `json:"workflow_id" gorm:"index"`
	NodeID       *uint     `json:"node_id" gorm:"index"`
	Name         string    `json:"name" gorm:"size:200;not null"`
	ArtifactType string    `json:"artifact_type" gorm:"size:80;index"` // document, code, script, image_prompt, test_case
	Content      string    `json:"content" gorm:"type:text"`
	Format       string    `json:"format" gorm:"size:40"` // markdown, python, javascript, json, plain
	CreatedAt    time.Time `json:"created_at"`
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
	ID            uint      `json:"id" gorm:"primaryKey"`
	WorkflowID    uint      `json:"workflow_id" gorm:"index"`
	ContextType   string    `json:"context_type" gorm:"size:80;index"`
	Scope         string    `json:"scope" gorm:"size:80;index"`
	Key           string    `json:"key" gorm:"size:120;index"`
	ValueJSON     string    `json:"value_json" gorm:"type:text"`
	IsLocked      bool      `json:"is_locked" gorm:"default:false"`
	Version       int       `json:"version" gorm:"default:1"`
	SourceNodeID  *uint     `json:"source_node_id" gorm:"index"`
	DisclosureLevel int     `json:"disclosure_level" gorm:"default:0"`
	Importance    int       `json:"importance" gorm:"default:5"`
	Tags          string    `json:"tags" gorm:"size:255"`
	Module        string    `json:"module" gorm:"size:120"`
	RelatedEntity string    `json:"related_entity" gorm:"size:120"`
	Summary       string    `json:"summary" gorm:"type:text"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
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
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
