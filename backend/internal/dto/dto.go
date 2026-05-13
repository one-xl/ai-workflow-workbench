package dto

import "ai-workflow-workbench/backend/internal/model"

type AnalyzeWorkflowRequest struct {
	OriginalRequirement string `json:"original_requirement" binding:"required"`
	ModelProviderID     uint   `json:"model_provider_id" binding:"required"`
}

type AIWorkflowPlan struct {
	Workflow struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"workflow"`
	Nodes []AINode `json:"nodes"`
	Edges []AIEdge `json:"edges"`
}

type AINode struct {
	TempID          string  `json:"temp_id"`
	ParentTempID    *string `json:"parent_temp_id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	NodeType        string  `json:"node_type"`
	Level           int     `json:"level"`
	Prompt          string  `json:"prompt"`
	Input           string  `json:"input"`
	EstimatedTokens int     `json:"estimated_tokens"`
	MaxOnceSolvable bool    `json:"max_once_solvable"`
	OrderIndex      int     `json:"order_index"`
}

type AIEdge struct {
	SourceTempID string `json:"source_temp_id"`
	TargetTempID string `json:"target_temp_id"`
	EdgeType     string `json:"edge_type"`
}

type WorkflowDetail struct {
	Workflow model.Workflow       `json:"workflow"`
	Nodes    []model.WorkflowNode `json:"nodes"`
	Edges    []model.WorkflowEdge `json:"edges"`
}

type PositionRequest struct {
	XPosition float64 `json:"x_position"`
	YPosition float64 `json:"y_position"`
}

type ProviderRequest struct {
	Name         string `json:"name" binding:"required"`
	ProviderType string `json:"provider_type" binding:"required"`
	BaseURL      string `json:"base_url" binding:"required"`
	APIKey       string `json:"api_key"`
	DefaultModel string `json:"default_model" binding:"required"`
	EndpointPath string `json:"endpoint_path"`
	IsActive     *bool  `json:"is_active"`
}

type GenerateConfigRequest struct {
	Tool string `json:"tool"`
}

type TokenEstimateMessage struct {
	Role    string `json:"role" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type TokenEstimateRequest struct {
	Model    string                 `json:"model" binding:"required"`
	Messages []TokenEstimateMessage `json:"messages" binding:"required"`
	TaskType string                 `json:"task_type"`
}

type TokenRange struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type EstimatedCost struct {
	MinUSD float64 `json:"min_usd"`
	MaxUSD float64 `json:"max_usd"`
}

type TokenEstimateResponse struct {
	Model            string         `json:"model"`
	TaskType         string         `json:"task_type"`
	InputTokens      int            `json:"input_tokens"`
	OutputTokenRange TokenRange     `json:"output_token_range"`
	TotalTokenRange  TokenRange     `json:"total_token_range"`
	EstimatedCost    *EstimatedCost `json:"estimated_cost"`
	PricingNote      string         `json:"pricing_note"`
}

type WorkflowProgressEvent struct {
	Workflow model.Workflow       `json:"workflow"`
	Nodes    []model.WorkflowNode `json:"nodes"`
}
