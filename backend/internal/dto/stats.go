package dto

type SystemStats struct {
	TotalUsers      int64 `json:"total_users"`
	TotalWorkflows  int64 `json:"total_workflows"`
	TotalNodes      int64 `json:"total_nodes"`
	TotalLogs       int64 `json:"total_logs"`
	TotalArtifacts  int64 `json:"total_artifacts"`
	TotalTokens     int64 `json:"total_tokens"`
	SuccessRate     float64 `json:"success_rate"`
	ActiveWorkflows int64 `json:"active_workflows"`
}
