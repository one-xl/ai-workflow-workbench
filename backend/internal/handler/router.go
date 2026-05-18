package handler

import (
	"ai-workflow-workbench/backend/internal/middleware"
	"ai-workflow-workbench/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Service *service.Service
}

func Register(r *gin.Engine, svc *service.Service) {
	h := &Handler{Service: svc}
	r.POST("/token/estimate", middleware.LocalUser(), h.EstimateTokens)

	auth := r.Group("/auth")
	{
		auth.POST("/register", h.Register)
		auth.POST("/login", h.Login)
	}

	// Templates are publicly readable (for login page preview)
	r.GET("/api/templates", h.ListTemplates)
	r.GET("/api/templates/:id", h.GetTemplate)

	api := r.Group("/api", middleware.Auth(svc.Config.JWTSecret))
	{
		api.POST("/templates/:id/import", h.ImportTemplate)
		api.DELETE("/templates/:id", h.DeleteTemplate)
		api.GET("/me", h.Me)
		api.POST("/token/estimate", h.EstimateTokens)

		api.POST("/workflows/analyze", h.AnalyzeWorkflow)
		api.GET("/workflows", h.ListWorkflows)
		api.GET("/workflows/:id", h.GetWorkflow)
		api.DELETE("/workflows/:id", h.DeleteWorkflow)
		api.POST("/workflows/:id/run", h.RunWorkflow)
		api.POST("/workflows/:id/cancel", h.CancelWorkflow)
		api.POST("/workflows/:id/save-as-template", h.SaveAsTemplate)
		api.POST("/workflows/:id/suggest-next-action", h.SuggestNextAction)
		api.GET("/workflows/:id/progress", h.GetProgress)
		api.GET("/workflows/:id/events", h.WorkflowEvents)
		api.GET("/workflows/:id/export", h.ExportWorkflow)
		api.GET("/workflows/:id/display-summary", h.GetWorkflowDisplaySummary)
		api.POST("/workflows/:id/display-mode", h.UpdateWorkflowDisplayMode)
		api.GET("/workflows/:id/artifact-tree", h.GetWorkflowArtifactTree)
		api.GET("/workflows/:id/media-preview", h.GetWorkflowMediaPreview)
		api.POST("/workflows/:id/external-control/enable", h.EnableExternalControl)
		api.POST("/workflows/:id/external-control/revoke", h.RevokeExternalControl)
		api.GET("/workflows/:id/external-events", h.ListExternalEvents)

		// Agent Connection
		api.POST("/workflows/:id/external-agent/connect-prompt", h.GenerateConnectPrompt)
		api.POST("/workflows/:id/external-agent/connection-code", h.CreateConnectionCode)

		api.GET("/workflows/:id/nodes", h.ListNodes)
		api.GET("/workflows/:id/nodes/:node_id", h.GetNode)
		api.PUT("/workflows/:id/nodes/:node_id", h.UpdateNode)
		api.PUT("/workflows/:id/nodes/:node_id/position", h.UpdateNodePosition)
		api.POST("/workflows/:id/nodes/:node_id/decompose", h.DecomposeNode)
		api.POST("/workflows/:id/nodes/:node_id/run", h.RunNode)
		api.POST("/workflows/:id/nodes/:node_id/skip", h.SkipNode)
		api.DELETE("/workflows/:id/nodes/:node_id", h.DeleteNode)
		api.GET("/workflows/:id/nodes/:node_id/execution-logs", h.ListNodeExecutionLogs)
		api.GET("/workflows/:id/nodes/:node_id/output-versions", h.ListNodeOutputVersions)
		api.POST("/workflows/:id/nodes/:node_id/output-versions/:version_id/rollback", h.RollbackNodeOutput)
		api.GET("/workflows/:id/nodes/:node_id/inputs", h.ListNodeInputs)

		// Edge CRUD
		api.GET("/workflows/:id/edges", h.ListEdges)
		api.POST("/workflows/:id/edges", h.CreateEdge)
		api.GET("/workflows/:id/edges/:edge_id", h.GetEdge)
		api.PATCH("/workflows/:id/edges/:edge_id", h.UpdateEdge)
		api.DELETE("/workflows/:id/edges/:edge_id", h.DeleteEdge)

		api.GET("/model-providers", h.ListProviders)
		api.POST("/model-providers", h.CreateProvider)
		api.PUT("/model-providers/:id", h.UpdateProvider)
		api.DELETE("/model-providers/:id", h.DeleteProvider)
		api.POST("/model-providers/:id/test", h.TestProvider)
		api.POST("/model-providers/:id/generate-config", h.GenerateProviderConfig)

		api.GET("/prompt-templates", h.ListPromptTemplates)
		api.POST("/prompt-templates", h.CreatePromptTemplate)
		api.PUT("/prompt-templates/:id", h.UpdatePromptTemplate)
		api.DELETE("/prompt-templates/:id", h.DeletePromptTemplate)

		api.GET("/execution-logs", h.ListExecutionLogs)
		api.GET("/workflows/:id/execution-logs", h.ListWorkflowExecutionLogs)

		// Context Memory & Disclosure
		api.GET("/workflows/:id/contexts", h.ListContexts)
		api.GET("/workflows/:id/contexts/:context_id", h.GetContext)
		api.POST("/workflows/:id/contexts", h.CreateContext)
		api.PUT("/workflows/:id/contexts/:context_id", h.UpdateContext)
		api.POST("/workflows/:id/contexts/:context_id/lock", h.LockContext)
		api.POST("/workflows/:id/contexts/:context_id/unlock", h.UnlockContext)
		api.GET("/workflows/:id/contracts", h.ListContracts)
		api.POST("/workflows/:id/contracts/check", h.CheckContractConsistency)

		// Progressive Disclosure
		api.POST("/workflows/:id/nodes/:node_id/context/minimal", h.GetMinimalContext)
		api.POST("/workflows/:id/nodes/:node_id/context/request", h.RequestContext)
		api.GET("/workflows/:id/nodes/:node_id/context/disclosures", h.ListNodeDisclosures)
		api.GET("/workflows/:id/context-requests", h.ListWorkflowContextRequests)
		api.POST("/workflows/:id/context-requests/:request_id/approve", h.ApproveContextRequest)
		api.POST("/workflows/:id/context-requests/:request_id/reject", h.RejectContextRequest)

		// Orchestrator
		api.POST("/workflows/:id/orchestrator/plan", h.OrchestratorPlan)
		api.POST("/workflows/:id/nodes/:node_id/orchestrator-run", h.OrchestratorRunNode)
		api.POST("/workflows/:id/orchestrator-run", h.OrchestratorRunWorkflow)
		api.GET("/workflows/:id/orchestrator-decisions", h.ListOrchestratorDecisions)
		api.GET("/workflows/:id/agent-state", h.GetAgentState)
		api.PUT("/workflows/:id/orchestrator-config", h.UpdateOrchestratorConfig)

		api.GET("/workflows/:id/artifacts", h.ListWorkflowArtifacts)
		api.GET("/artifacts", h.ListArtifacts)
		api.GET("/artifacts/:id", h.GetArtifact)
		api.GET("/artifacts/:id/download", h.DownloadArtifact)
		api.DELETE("/artifacts/:id", h.DeleteArtifact)
		api.GET("/artifacts/:id/versions", h.ListArtifactVersions)
		api.POST("/artifacts/:id/versions/:version_id/rollback", h.RollbackArtifact)

		// Quality Gate
		api.POST("/workflows/:id/quality-gate/run", h.RunQualityGate)
		api.GET("/workflows/:id/quality-gate/latest", h.GetLatestQualityGate)
		api.GET("/workflows/:id/quality-gate/issues", h.GetQualityGateIssues)
		api.POST("/workflows/:id/quality-gate/force", h.ForcePassQualityGate)

		api.GET("/admin/stats", h.GetSystemStats)

		// Model Plunger connectivity-test proxy. Formal workflow execution uses
		// Workbench LLMClient or external executors, not Model Plunger as orchestrator.
		mp := api.Group("/model-plunger")
		{
			mp.GET("/health", h.MPHealth)
			mp.GET("/providers", h.MPListProviders)
			mp.GET("/providers/:id/models", h.MPListModels)
			mp.POST("/providers/:id/test", h.MPTestProvider)
			mp.POST("/models/select", h.MPSelectModel)
			mp.POST("/chat/completions", h.MPChatCompletion)
			mp.POST("/config/generate", h.MPGenerateConfig)
			mp.GET("/model-call-logs", h.MPListModelCallLogs)
		}
	}

	external := r.Group("/api/external")
	{
		// Workflow entry & creation
		external.POST("/workflow-entry", h.WorkflowEntry)
		external.POST("/workflows/create-from-prompt", h.CreateFromPrompt)
		external.POST("/workflows/create-custom", h.CreateCustomWorkflow)
		external.POST("/agent-connections/exchange", h.ExchangeConnectionCode)

		// Telemetry (lightweight progress reporting)
		external.POST("/workflows/:id/telemetry/progress", h.TelemetryProgress)
		external.POST("/workflows/:id/telemetry/complete", h.TelemetryComplete)
		external.POST("/workflows/:id/attach-agent", h.AttachAgent)

		// Existing external control endpoints
		external.GET("/workflows/:id/state", h.ExternalWorkflowState)
		external.GET("/workflows/:id/nodes", h.ExternalWorkflowNodes)
		external.GET("/workflows/:id/nodes/:node_id", h.ExternalWorkflowNode)
		external.POST("/workflows/:id/context/request", h.ExternalRequestContext)
		external.POST("/workflows/:id/nodes/:node_id/run", h.ExternalRunNode)
		external.POST("/workflows/:id/nodes/:node_id/output", h.ExternalWriteNodeOutput)
		external.POST("/workflows/:id/contracts/:context_id/lock", h.ExternalLockContract)
		external.POST("/workflows/:id/contract-check", h.ExternalContractCheck)
		external.POST("/workflows/:id/delivery/package", h.ExternalPackageDelivery)
		external.POST("/workflows/:id/self-optimize/start", h.ExternalStartSelfOptimization)
		external.POST("/workflows/:id/events", h.ExternalReportEvent)
		external.POST("/workflows/:id/suggest-next-action", h.ExternalSuggestNextAction)
		external.POST("/workflows/:id/quality-gate/run", h.ExternalRunQualityGate)
		external.GET("/workflows/:id/quality-gate/latest", h.ExternalGetQualityGate)
		external.GET("/workflows/:id/quality-gate/issues", h.ExternalGetQualityGateIssues)
		external.POST("/workflows/:id/nodes/:node_id/output-versions/:version_id/rollback", h.ExternalRollbackNodeOutput)
		external.POST("/workflows/:id/artifacts/:artifact_id/versions/:version_id/rollback", h.ExternalRollbackArtifact)
		external.GET("/workflows/:id/artifacts", h.ExternalGetDeliveryArtifacts)

		// Node deletion & Edge CRUD (external)
		external.DELETE("/workflows/:id/nodes/:node_id", h.DeleteNode)
		external.GET("/workflows/:id/edges", h.ListEdges)
		external.POST("/workflows/:id/edges", h.CreateEdge)
		external.GET("/workflows/:id/edges/:edge_id", h.GetEdge)
		external.PATCH("/workflows/:id/edges/:edge_id", h.UpdateEdge)
		external.DELETE("/workflows/:id/edges/:edge_id", h.DeleteEdge)
		external.GET("/workflows/:id/nodes/:node_id/inputs", h.ListNodeInputs)
	}
}
