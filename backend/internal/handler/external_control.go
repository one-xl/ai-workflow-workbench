package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/realtime"
	"ai-workflow-workbench/backend/internal/security"
	"ai-workflow-workbench/backend/pkg/response"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const externalTokenTTL = 24 * time.Hour
const maxExternalArtifactBytes = 256 * 1024
const maxExternalArtifactsBytes = 1024 * 1024

type externalControlEnableRequest struct {
	ReadOnly                   bool     `json:"read_only"`
	ExternalOrchestratorName   string   `json:"external_orchestrator_name"`
	ExternalOrchestratorSource string   `json:"external_orchestrator_source"`
	ExternalSessionID          string   `json:"external_session_id"`
	ExpiresInHours             int      `json:"expires_in_hours"`
	Scopes                     []string `json:"scopes"`
}

type externalContextRequest struct {
	NodeID          uint   `json:"node_id"`
	RequestType     string `json:"request_type"`
	TargetLevel     int    `json:"target_level"`
	TargetModule    string `json:"target_module"`
	TargetKey       string `json:"target_key"`
	Reason          string `json:"reason"`
	ExternalTraceID string `json:"external_trace_id"`
}

type externalArtifactPayload struct {
	ArtifactType string `json:"artifact_type"`
	Title        string `json:"title"`
	ContentText  string `json:"content_text"`
	ContentJSON  string `json:"content_json"`
	Format       string `json:"format"`
	PreviewURL   string `json:"preview_url"`
	DownloadURL  string `json:"download_url"`
}

type externalContextUpdate struct {
	ContextType string `json:"context_type"`
	Scope       string `json:"scope"`
	Key         string `json:"key"`
	ValueJSON   string `json:"value_json"`
	Summary     string `json:"summary"`
}

type externalWorkspacePayload struct {
	Mode        string `json:"mode"`
	Path        string `json:"path"`
	Openable    bool   `json:"openable"`
	Description string `json:"description"`
}

type externalDeliveryPayload struct {
	OpenMode     string `json:"open_mode"`
	DownloadURL  string `json:"download_url"`
	ArtifactRoot string `json:"artifact_root"`
	PackageReady bool   `json:"package_ready"`
}

type externalNodeOutputRequest struct {
	Output               string                    `json:"output"`
	OutputSummary        string                    `json:"output_summary"`
	ContextDigest        string                    `json:"context_digest"`
	GeneratedBy          string                    `json:"generated_by"`
	ExecutorType         string                    `json:"executor_type"`
	ExecutorSource       string                    `json:"executor_source"`
	ExternalExecutorName string                    `json:"external_executor_name"`
	ExternalTaskID       string                    `json:"external_task_id"`
	ExternalTraceID      string                    `json:"external_trace_id"`
	Artifacts            []externalArtifactPayload `json:"artifacts"`
	ContextUpdates       []externalContextUpdate   `json:"context_updates"`
	ContractCandidates   []externalContextUpdate   `json:"contract_candidates"`
	Workspace            externalWorkspacePayload  `json:"workspace"`
	Delivery             externalDeliveryPayload   `json:"delivery"`
	Issues               []string                  `json:"issues"`
}

type externalEventRequest struct {
	EventType       string          `json:"event_type"`
	NodeID          *uint           `json:"node_id"`
	Message         string          `json:"message"`
	Progress        int             `json:"progress"`
	ExternalTraceID string          `json:"external_trace_id"`
	AgentName       string          `json:"agent_name"`
	AgentSource     string          `json:"agent_source"`
	ExecutorType    string          `json:"executor_type"`
	Severity        string          `json:"severity"`
	Payload         json.RawMessage `json:"payload"`
}

func (h *Handler) EnableExternalControl(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}
	var req externalControlEnableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	token, err := newExternalToken()
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	hours := req.ExpiresInHours
	if hours <= 0 || hours > 168 {
		hours = int(externalTokenTTL / time.Hour)
	}
	expiresAt := time.Now().Add(time.Duration(hours) * time.Hour)
	updates := map[string]interface{}{
		"orchestrator_mode":                "external",
		"executor_mode":                    "mixed",
		"control_mode":                     "web_external_controlled",
		"external_orchestrator_name":       req.ExternalOrchestratorName,
		"external_orchestrator_source":     defaultString(req.ExternalOrchestratorSource, "unknown"),
		"external_session_id":              req.ExternalSessionID,
		"allow_external_control":           true,
		"allow_external_node_output":       !req.ReadOnly,
		"allow_external_delivery_trigger":  !req.ReadOnly,
		"allow_external_self_optimization": !req.ReadOnly,
		"external_control_token_hash":      hashExternalToken(token),
		"external_control_scopes":          strings.Join(normalizeExternalScopes(req.Scopes, req.ReadOnly), ","),
		"external_control_enabled":         true,
		"external_control_expires_at":      expiresAt,
		"external_control_read_only":       req.ReadOnly,
	}
	if err := h.Service.DB.Model(&workflow).Updates(updates).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_control_enabled", "External control token generated", "", nil)
	response.OK(c, gin.H{
		"token":      token,
		"expires_at": expiresAt,
		"api_base":   fmt.Sprintf("/api/external/workflows/%d", workflow.ID),
		"read_only":  req.ReadOnly,
		"scopes":     normalizeExternalScopes(req.Scopes, req.ReadOnly),
	})
}

func (h *Handler) RevokeExternalControl(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}
	if err := h.Service.DB.Model(&workflow).Updates(map[string]interface{}{
		"allow_external_control":           false,
		"allow_external_node_output":       false,
		"allow_external_delivery_trigger":  false,
		"allow_external_self_optimization": false,
		"external_control_token_hash":      "",
		"external_control_enabled":         false,
	}).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_control_revoked", "External control revoked", workflow.ExternalTraceID, nil)
	response.OK(c, gin.H{"revoked": true})
}

func (h *Handler) ListExternalEvents(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var workflow model.Workflow
	if err := h.Service.DB.Where("user_id = ?", userID(c)).First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return
	}
	var items []model.ExternalEvent
	h.Service.DB.Where("workflow_id = ?", workflowID).Order("created_at desc").Limit(100).Find(&items)
	response.OK(c, items)
}

func (h *Handler) ExternalWorkflowState(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_state")
	if !ok {
		return
	}
	response.OK(c, workflow)
}

func (h *Handler) ExternalWorkflowNodes(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_nodes")
	if !ok {
		return
	}
	var nodes []model.WorkflowNode
	var edges []model.WorkflowEdge
	h.Service.DB.Where("workflow_id = ? AND deleted_at IS NULL", workflow.ID).Order("order_index asc").Find(&nodes)
	h.Service.DB.Where("workflow_id = ? AND deleted_at IS NULL", workflow.ID).Find(&edges)
	response.OK(c, gin.H{"nodes": nodes, "edges": edges})
}

func (h *Handler) ExternalWorkflowNode(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_nodes")
	if !ok {
		return
	}
	nodeID, _ := paramUint(c, "node_id")
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflow.ID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "node not found")
		return
	}
	response.OK(c, node)
}

func (h *Handler) ExternalRequestContext(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "request_context")
	if !ok {
		return
	}
	var req externalContextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.Error(c, 400, "reason is required")
		return
	}
	request := model.ContextRequest{
		WorkflowID:      workflow.ID,
		NodeID:          req.NodeID,
		RequestType:     req.RequestType,
		TargetLevel:     req.TargetLevel,
		TargetModule:    req.TargetModule,
		TargetKey:       req.TargetKey,
		Reason:          req.Reason,
		Status:          "pending",
		RequestedBy:     "external_agent",
		ExternalTraceID: req.ExternalTraceID,
	}
	if err := h.Service.DB.Create(&request).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, &req.NodeID, "external_context_requested", req.Reason, req.ExternalTraceID, nil)
	response.OK(c, request)
}

func (h *Handler) ExternalRunNode(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "run_node")
	if !ok {
		return
	}
	nodeID, _ := paramUint(c, "node_id")
	node, err := h.Service.RunNode(c.Request.Context(), workflow.UserID, workflow.ID, nodeID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, &nodeID, "external_requested_internal_run", "External controller requested internal node execution", workflow.ExternalTraceID, nil)
	response.OK(c, node)
}

func (h *Handler) ExternalWriteNodeOutput(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "write_output")
	if !ok {
		return
	}
	nodeID, _ := paramUint(c, "node_id")
	if !workflow.AllowExternalNodeOutput {
		h.saveExternalEvent(workflow.ID, &nodeID, "external_writeback_rejected", "external output writeback is disabled", "", nil)
		response.Error(c, 403, "external output writeback is disabled")
		return
	}
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflow.ID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "node not found")
		return
	}
	var req externalNodeOutputRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	if err := h.validateExternalWriteback(workflow, nodeID, req); err != nil {
		h.rejectExternalWriteback(c, workflow.ID, &nodeID, req.ExternalTraceID, err.Error())
		return
	}
	warnings := externalWritebackWarnings(req)
	summary := strings.TrimSpace(req.OutputSummary)
	if summary == "" {
		summary = autoSummary(req.Output)
	}
	// Save current output as a version before overwriting
	saveNodeOutputSnapshot(h, workflow.ID, nodeID, node, 0, nil, "auto-saved before external writeback")
	contractResult, _ := h.Service.Context.ValidateAgainstLockedContracts(workflow.ID, nodeID, req.Output)
	contractJSON, _ := json.Marshal(contractResult)
	err := h.Service.DB.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"status":                     "completed",
			"output":                     req.Output,
			"output_summary":             summary,
			"context_digest":             req.ContextDigest,
			"executor_type":              defaultString(req.ExecutorType, "external_agent"),
			"executor_source":            defaultString(req.ExecutorSource, "external_tool"),
			"external_executor_name":     req.ExternalExecutorName,
			"external_task_id":           req.ExternalTaskID,
			"external_trace_id":          req.ExternalTraceID,
			"generated_by":               defaultString(req.GeneratedBy, "external_agent"),
			"output_origin":              "external_written",
			"output_validation_status":   validationStatusForWarnings(warnings),
			"contract_check_status":      "pass",
			"contract_check_result_json": string(contractJSON),
		}
		if err := tx.Model(&node).Updates(updates).Error; err != nil {
			return err
		}
		workflowUpdates := externalWorkflowDisplayUpdates(workflow, req)
		if len(workflowUpdates) > 0 {
			if err := tx.Model(&model.Workflow{}).Where("id = ?", workflow.ID).Updates(workflowUpdates).Error; err != nil {
				return err
			}
		}
		for _, artifact := range req.Artifacts {
			title := defaultString(artifact.Title, node.Title)
			format := defaultString(artifact.Format, "plain")
			// Check if an artifact with the same name/type/node already exists
			var existing model.Artifact
			err := tx.Where("workflow_id = ? AND node_id = ? AND artifact_type = ? AND name = ?",
				workflow.ID, nodeID, artifact.ArtifactType, title).First(&existing).Error
			if err == nil {
				// Save old version before updating
				saveArtifactSnapshot(h, existing, 0, nil, "auto-saved before external update")
				// Update existing artifact
				updates := map[string]interface{}{
					"content":           artifact.ContentText,
					"content_json":      artifact.ContentJSON,
					"format":            format,
					"preview_url":       artifact.PreviewURL,
					"download_url":      artifact.DownloadURL,
					"source":            "external",
					"external_trace_id": req.ExternalTraceID,
					"generated_by":      defaultString(req.GeneratedBy, "external_agent"),
					"executor_type":     defaultString(req.ExecutorType, "external_agent"),
					"validation_status": validationStatusForWarnings(warnings),
				}
				if err := tx.Model(&existing).Updates(updates).Error; err != nil {
					return err
				}
			} else {
				// Create new artifact
				if err := tx.Create(&model.Artifact{
					UserID: workflow.UserID, WorkflowID: workflow.ID, NodeID: &nodeID,
					Name: title, ArtifactType: artifact.ArtifactType, Content: artifact.ContentText,
					ContentJSON: artifact.ContentJSON,
					Format:      format, Source: "external", ExternalTraceID: req.ExternalTraceID,
					GeneratedBy:      defaultString(req.GeneratedBy, "external_agent"),
					ExecutorType:     defaultString(req.ExecutorType, "external_agent"),
					ValidationStatus: validationStatusForWarnings(warnings),
					PreviewURL:       artifact.PreviewURL, DownloadURL: artifact.DownloadURL,
				}).Error; err != nil {
					return err
				}
			}
		}
		for _, update := range req.ContextUpdates {
			if err := saveExternalContext(tx, workflow.ID, nodeID, update, false); err != nil {
				return err
			}
		}
		for _, candidate := range req.ContractCandidates {
			candidate.ContextType = defaultString(candidate.ContextType, "contract_candidate")
			if err := saveExternalContext(tx, workflow.ID, nodeID, candidate, false); err != nil {
				return err
			}
		}
		return tx.Create(&model.ExecutionLog{
			WorkflowID:      workflow.ID,
			NodeID:          &nodeID,
			Status:          "completed",
			Source:          "external_writeback",
			RequestPayload:  fmt.Sprintf("external_trace_id=%s generated_by=%s", req.ExternalTraceID, req.GeneratedBy),
			ResponsePayload: autoSummary(req.Output),
			ProviderID:      req.ExecutorType,
			Model:           req.GeneratedBy,
		}).Error
	})
	if err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	for _, issue := range req.Issues {
		h.saveExternalEvent(workflow.ID, &nodeID, "external_issue", issue, req.ExternalTraceID, nil)
	}
	for _, warning := range warnings {
		h.saveExternalEvent(workflow.ID, &nodeID, "external_writeback_warning", warning, req.ExternalTraceID, nil)
	}
	if req.Workspace.Mode != "" && req.Workspace.Mode != "none" {
		payload, _ := json.Marshal(req.Workspace)
		h.saveExternalEvent(workflow.ID, &nodeID, "external_workspace_reported", defaultString(req.Workspace.Description, "External workspace reported"), req.ExternalTraceID, payload)
	}
	h.refreshWorkflowProgress(workflow.ID)
	h.saveExternalEvent(workflow.ID, &nodeID, "external_output_written", "External node output written back", req.ExternalTraceID, nil)
	h.publishExternalRefresh(workflow.ID, nodeID)
	response.OK(c, gin.H{"saved": true, "output_summary": summary, "contract_check": contractResult})
}

func (h *Handler) ExternalLockContract(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "lock_contract")
	if !ok {
		return
	}
	if !workflow.AllowExternalContractModification {
		h.saveExternalEvent(workflow.ID, nil, "external_contract_lock_rejected", "external contract modification requires explicit enablement", "", nil)
		response.Error(c, 403, "external contract modification requires explicit enablement")
		return
	}
	contextID, _ := paramUint(c, "context_id")
	var req struct {
		Reason          string `json:"reason"`
		ExternalTraceID string `json:"external_trace_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		response.Error(c, 400, "reason is required")
		return
	}
	if err := h.Service.Contract.LockContext(contextID); err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_contract_locked", req.Reason, req.ExternalTraceID, nil)
	response.OK(c, gin.H{"locked": true})
}

func (h *Handler) ExternalContractCheck(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_state")
	if !ok {
		return
	}
	result, err := h.Service.Contract.CheckContractConsistency(workflow.ID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_contract_check_requested", "External controller requested contract check", workflow.ExternalTraceID, nil)
	response.OK(c, result)
}

func (h *Handler) ExternalPackageDelivery(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "trigger_delivery")
	if !ok {
		return
	}
	if !workflow.AllowExternalDeliveryTrigger {
		h.saveExternalEvent(workflow.ID, nil, "external_delivery_rejected", "external delivery trigger is disabled", "", nil)
		response.Error(c, 403, "external delivery trigger is disabled")
		return
	}
	if err := h.Service.DB.Model(&workflow).Updates(map[string]interface{}{"delivery_status": "packaged"}).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_delivery_packaged", "External controller requested delivery package", workflow.ExternalTraceID, nil)
	response.OK(c, gin.H{"delivery_status": "packaged"})
}

func (h *Handler) ExternalStartSelfOptimization(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "trigger_self_optimization")
	if !ok {
		return
	}
	if !workflow.AllowExternalSelfOptimization {
		h.saveExternalEvent(workflow.ID, nil, "external_self_optimization_rejected", "external self-optimization is disabled", "", nil)
		response.Error(c, 403, "external self-optimization is disabled")
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_self_optimization_started", "External controller requested bounded self-optimization", workflow.ExternalTraceID, nil)
	response.OK(c, gin.H{"status": "queued", "max_iterations": 3})
}

func (h *Handler) ExternalReportEvent(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_state")
	if !ok {
		return
	}
	var req externalEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}
	if strings.TrimSpace(req.EventType) == "" {
		response.Error(c, 400, "event_type is required")
		return
	}
	h.saveExternalEventWithAgent(workflow.ID, req.NodeID, req.EventType, req.Message, req.ExternalTraceID, req.Progress, req.AgentName, req.AgentSource, req.ExecutorType, req.Severity, req.Payload)
	response.OK(c, gin.H{"recorded": true})
}

type scopeDeniedInfo struct {
	RequiredScope string   `json:"required_scope"`
	CurrentScopes []string `json:"current_scopes"`
	ReadOnly      bool     `json:"read_only"`
	Reason        string   `json:"reason"`
}

func (h *Handler) externalWorkflow(c *gin.Context, allowReadOnly bool, scope string) (model.Workflow, bool) {
	workflowID, _ := paramUint(c, "id")
	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "workflow not found")
		return workflow, false
	}
	if err := verifyExternalAccess(c, workflow, allowReadOnly, scope); err != nil {
		denial := scopeDeniedInfo{
			RequiredScope: scope,
			CurrentScopes: parseScopeCSV(workflow.ExternalControlScopes),
			ReadOnly:      workflow.ExternalControlReadOnly,
			Reason:        err.Error(),
		}
		denialJSON, _ := json.Marshal(denial)
		h.saveExternalEvent(workflow.ID, nil, "external_access_rejected", err.Error(), "", denialJSON)
		response.ErrorDetail(c, 401, err.Error(), gin.H{
			"error":          "insufficient_scope",
			"required_scope": scope,
			"current_scopes": parseScopeCSV(workflow.ExternalControlScopes),
		})
		return workflow, false
	}
	return workflow, true
}

func verifyExternalAccess(c *gin.Context, workflow model.Workflow, allowReadOnly bool, scope string) error {
	if !workflow.ExternalControlEnabled || !workflow.AllowExternalControl {
		return errors.New("external control is disabled")
	}
	if workflow.ExternalControlExpiresAt != nil && time.Now().After(*workflow.ExternalControlExpiresAt) {
		return errors.New("external control token expired")
	}
	if workflow.ExternalControlReadOnly && !allowReadOnly {
		return errors.New("external control is read-only")
	}
	token := strings.TrimSpace(c.GetHeader("X-External-Control-Token"))
	if token == "" {
		auth := strings.TrimSpace(c.GetHeader("Authorization"))
		if strings.HasPrefix(auth, "Bearer ") {
			token = strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		}
	}
	if token == "" || workflow.ExternalControlTokenHash == "" {
		return errors.New("external control token is required")
	}
	if subtle.ConstantTimeCompare([]byte(hashExternalToken(token)), []byte(workflow.ExternalControlTokenHash)) != 1 {
		return errors.New("invalid external control token")
	}
	if !externalScopeAllowed(workflow.ExternalControlScopes, scope) {
		return fmt.Errorf("external token missing required scope: %s", scope)
	}
	return nil
}

func (h *Handler) saveExternalEvent(workflowID uint, nodeID *uint, eventType, message, traceID string, payload json.RawMessage) {
	h.saveExternalEventWithAgent(workflowID, nodeID, eventType, message, traceID, 0, "", "", "", "", payload)
}

func (h *Handler) saveExternalEventWithProgress(workflowID uint, nodeID *uint, eventType, message, traceID string, progress int, payload json.RawMessage) {
	h.saveExternalEventWithAgent(workflowID, nodeID, eventType, message, traceID, progress, "", "", "", "", payload)
}

func (h *Handler) saveExternalEventWithAgent(workflowID uint, nodeID *uint, eventType, message, traceID string, progress int, agentName, agentSource, executorType, severity string, payload json.RawMessage) {
	payloadText := ""
	if len(payload) > 0 {
		payloadText = string(payload)
	}
	if severity == "" {
		severity = "info"
	}
	event := model.ExternalEvent{
		WorkflowID:      workflowID,
		NodeID:          nodeID,
		EventType:       eventType,
		Message:         message,
		Progress:        progress,
		ExternalTraceID: traceID,
		ExternalSource:  agentSource,
		ExternalName:    agentName,
		ExecutorType:    executorType,
		Severity:        severity,
		PayloadJSON:     payloadText,
	}
	h.Service.DB.Create(&event)
	h.Service.Events.Publish(workflowID, realtime.Event{Type: "external_event", Data: event})
}

func (h *Handler) publishExternalRefresh(workflowID, nodeID uint) {
	var node model.WorkflowNode
	if err := h.Service.DB.First(&node, nodeID).Error; err == nil {
		h.Service.Events.Publish(workflowID, realtime.Event{Type: "node", Data: node})
	}
	if snapshot, err := h.Service.ProgressSnapshot(workflowID); err == nil {
		h.Service.Events.Publish(workflowID, realtime.Event{Type: "workflow", Data: snapshot})
	}
}

func (h *Handler) refreshWorkflowProgress(workflowID uint) {
	var total, done int64
	h.Service.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ? AND status <> ?", workflowID, "skipped").Count(&total)
	h.Service.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ? AND status = ?", workflowID, "completed").Count(&done)
	progress := 0
	if total > 0 {
		progress = int(done * 100 / total)
	}
	status := "pending"
	if progress == 100 {
		status = "completed"
	} else if progress > 0 {
		status = "running"
	}
	h.Service.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Updates(map[string]interface{}{"progress": progress, "status": status})
}

func newExternalToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func hashExternalToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func normalizeExternalScopes(requested []string, readOnly bool) []string {
	allowed := map[string]bool{
		"read_state": true, "read_nodes": true, "request_context": true, "run_node": true, "write_output": true,
		"write_artifact": true, "lock_contract": true, "trigger_delivery": true, "trigger_self_optimization": true,
		"trigger_quality_gate": true, "edit_workflow": true, "admin": true,
	}
	defaultScopes := []string{"read_state", "read_nodes", "request_context"}
	if !readOnly {
		defaultScopes = append(defaultScopes, "run_node", "write_output", "write_artifact", "trigger_delivery", "trigger_self_optimization", "trigger_quality_gate", "edit_workflow")
	}
	source := requested
	if len(source) == 0 {
		source = defaultScopes
	}
	seen := map[string]bool{}
	var scopes []string
	for _, item := range source {
		scope := strings.TrimSpace(item)
		if !allowed[scope] || seen[scope] {
			continue
		}
		if readOnly && scope != "read_state" && scope != "read_nodes" && scope != "request_context" && scope != "admin" {
			continue
		}
		seen[scope] = true
		scopes = append(scopes, scope)
	}
	if len(scopes) == 0 {
		return []string{"read_state"}
	}
	return scopes
}

func externalScopeAllowed(scopeCSV, required string) bool {
	if strings.TrimSpace(required) == "" {
		return true
	}
	for _, scope := range strings.Split(scopeCSV, ",") {
		scope = strings.TrimSpace(scope)
		if scope == "admin" || scope == required {
			return true
		}
	}
	return false
}

func parseScopeCSV(scopeCSV string) []string {
	var scopes []string
	for _, s := range strings.Split(scopeCSV, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			scopes = append(scopes, s)
		}
	}
	if scopes == nil {
		return []string{}
	}
	return scopes
}

func autoSummary(output string) string {
	text := strings.TrimSpace(output)
	if text == "" {
		return "External output was written without body content."
	}
	runes := []rune(text)
	if len(runes) > 180 {
		return string(runes[:180]) + "..."
	}
	return text
}

func validArtifactType(value string) bool {
	switch value {
	case "code_file", "code_patch", "code_zip", "readme", "api_doc", "database_design", "deployment_doc", "test_case",
		"image", "prompt", "negative_prompt", "image_params", "image_variation",
		"video", "storyboard", "video_script", "voiceover", "shot_prompt", "video_params",
		"document", "markdown", "json", "pdf":
		return true
	default:
		return false
	}
}

func validExecutorType(value string) bool {
	switch defaultString(value, "external_agent") {
	case "internal_llm", "external_agent", "external_codex", "external_gemini", "external_mimo",
		"external_cursor", "external_claude_code", "external_antigravity",
		"image_generation", "video_generation", "manual", "webhook", "mcp_tool":
		return true
	default:
		return false
	}
}

func validWorkspaceMode(value string) bool {
	switch defaultString(value, "none") {
	case "local_folder", "remote_url", "uploaded_artifact", "none":
		return true
	default:
		return false
	}
}

func validDeliveryOpenMode(value string) bool {
	switch defaultString(value, "none") {
	case "download", "open_folder", "both", "none":
		return true
	default:
		return false
	}
}

func externalWorkflowDisplayUpdates(workflow model.Workflow, req externalNodeOutputRequest) map[string]interface{} {
	updates := map[string]interface{}{}
	workspaceMode := strings.TrimSpace(req.Workspace.Mode)
	workspacePath := strings.TrimSpace(req.Workspace.Path)
	openMode := strings.TrimSpace(req.Delivery.OpenMode)
	if openMode != "" {
		updates["delivery_open_mode"] = openMode
	}
	if workspaceMode == "local_folder" && workspacePath != "" {
		updates["local_workspace_path"] = workspacePath
		updates["external_workspace_path"] = workspacePath
		if openMode == "" {
			updates["delivery_open_mode"] = "open_folder"
		}
	}
	if workspaceMode == "remote_url" && workspacePath != "" {
		updates["external_workspace_path"] = workspacePath
	}
	if req.Delivery.DownloadURL != "" && openMode == "" {
		updates["delivery_open_mode"] = "download"
	}
	if req.Delivery.PackageReady {
		updates["delivery_status"] = "packaged"
	}
	if workflow.ResultPreviewMode == "" {
		switch {
		case workflow.DeliveryType == "code_project" || strings.Contains(workflow.DeliveryType, "code"):
			updates["result_preview_mode"] = "file_tree"
		case workflow.DeliveryType == "image_result":
			updates["result_preview_mode"] = "image_gallery"
		case workflow.DeliveryType == "video_result":
			updates["result_preview_mode"] = "video_player"
		}
	}
	return updates
}

func (h *Handler) validateExternalWriteback(workflow model.Workflow, nodeID uint, req externalNodeOutputRequest) error {
	if !validExecutorType(req.ExecutorType) {
		return fmt.Errorf("unsupported executor_type: %s", req.ExecutorType)
	}
	if !validWorkspaceMode(req.Workspace.Mode) {
		return fmt.Errorf("unsupported workspace.mode: %s", req.Workspace.Mode)
	}
	if !validDeliveryOpenMode(req.Delivery.OpenMode) {
		return fmt.Errorf("unsupported delivery.open_mode: %s", req.Delivery.OpenMode)
	}
	totalArtifactBytes := 0
	for _, artifact := range req.Artifacts {
		if !externalScopeAllowed(workflow.ExternalControlScopes, "write_artifact") {
			return errors.New("external token missing required scope: write_artifact")
		}
		if !validArtifactType(artifact.ArtifactType) {
			return fmt.Errorf("unsupported artifact_type: %s", artifact.ArtifactType)
		}
		size := len([]byte(artifact.ContentText))
		if size > maxExternalArtifactBytes {
			return fmt.Errorf("artifact %s exceeds %d bytes", artifact.ArtifactType, maxExternalArtifactBytes)
		}
		totalArtifactBytes += size
	}
	if totalArtifactBytes > maxExternalArtifactsBytes {
		return fmt.Errorf("artifacts exceed total limit of %d bytes", maxExternalArtifactsBytes)
	}
	for _, update := range req.ContextUpdates {
		if err := validateExternalContextUpdate(update); err != nil {
			return err
		}
	}
	for _, candidate := range req.ContractCandidates {
		if err := validateExternalContextUpdate(candidate); err != nil {
			return fmt.Errorf("invalid contract candidate: %v", err)
		}
	}
	return nil
}

func validateExternalContextUpdate(update externalContextUpdate) error {
	if strings.TrimSpace(update.Key) == "" {
		return errors.New("context update key is required")
	}
	if strings.TrimSpace(update.ValueJSON) == "" {
		return nil
	}
	var val interface{}
	if err := json.Unmarshal([]byte(update.ValueJSON), &val); err != nil {
		return fmt.Errorf("invalid context update JSON for %s: %v", update.Key, err)
	}
	return nil
}

func externalWritebackWarnings(req externalNodeOutputRequest) []string {
	var warnings []string
	for _, hit := range security.DetectDangerousOutput(req.Output) {
		warnings = append(warnings, "dangerous output pattern detected: "+hit)
	}
	for _, artifact := range req.Artifacts {
		if strings.HasPrefix(artifact.ArtifactType, "code_") {
			warnings = append(warnings, fmt.Sprintf("code artifact %s was stored only; Workbench did not execute it", defaultString(artifact.Title, artifact.ArtifactType)))
		}
		if strings.HasPrefix(artifact.ArtifactType, "code_") {
			for _, hit := range security.DetectDangerousOutput(artifact.ContentText) {
				warnings = append(warnings, fmt.Sprintf("dangerous command pattern detected in artifact %s: %s", artifact.Title, hit))
			}
		}
	}
	if len(req.ContractCandidates) > 0 {
		warnings = append(warnings, "contract candidates saved as pending context only; they were not locked automatically")
	}
	return warnings
}

func validationStatusForWarnings(warnings []string) string {
	if len(warnings) > 0 {
		return "warning"
	}
	return "checked"
}

func (h *Handler) rejectExternalWriteback(c *gin.Context, workflowID uint, nodeID *uint, traceID, message string) {
	h.saveExternalEvent(workflowID, nodeID, "external_writeback_rejected", message, traceID, nil)
	if strings.Contains(message, "missing required scope") {
		response.ErrorDetail(c, 400, message, gin.H{
			"error": "insufficient_scope",
		})
		return
	}
	response.Error(c, 400, message)
}

func saveExternalContext(tx *gorm.DB, workflowID, nodeID uint, update externalContextUpdate, locked bool) error {
	if strings.TrimSpace(update.Key) == "" {
		return errors.New("context update key is required")
	}
	if strings.TrimSpace(update.ValueJSON) == "" {
		update.ValueJSON = "{}"
	}
	var val interface{}
	if err := json.Unmarshal([]byte(update.ValueJSON), &val); err != nil {
		return fmt.Errorf("invalid context value_json for %s: %v", update.Key, err)
	}
	ctx := model.ProjectContext{
		WorkflowID:   workflowID,
		ContextType:  defaultString(update.ContextType, "external_update"),
		Scope:        defaultString(update.Scope, "global"),
		Key:          update.Key,
		ValueJSON:    update.ValueJSON,
		IsLocked:     locked,
		Version:      1,
		SourceNodeID: &nodeID,
		Summary:      update.Summary,
	}
	return tx.Create(&ctx).Error
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

// --- External Suggest Next Action ---

func (h *Handler) ExternalSuggestNextAction(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_nodes")
	if !ok {
		return
	}
	var nodes []model.WorkflowNode
	h.Service.DB.Where("workflow_id = ?", workflow.ID).Order("order_index asc").Find(&nodes)

	var edges []model.WorkflowEdge
	h.Service.DB.Where("workflow_id = ?", workflow.ID).Find(&edges)

	depMap := map[uint][]uint{}
	for _, e := range edges {
		depMap[e.TargetNodeID] = append(depMap[e.TargetNodeID], e.SourceNodeID)
	}
	nodeMap := map[uint]model.WorkflowNode{}
	for _, n := range nodes {
		nodeMap[n.ID] = n
	}

	type nodeSuggestion struct {
		NodeID                uint   `json:"node_id"`
		Title                 string `json:"title"`
		NodeType              string `json:"node_type"`
		Reason                string `json:"reason"`
		RequiredContextLevels []int  `json:"required_context_levels"`
	}

	var nextAvailable []nodeSuggestion
	var failedNodes []nodeSuggestion
	var blockedNodes []nodeSuggestion

	for _, n := range nodes {
		switch n.Status {
		case "failed":
			failedNodes = append(failedNodes, nodeSuggestion{
				NodeID: n.ID, Title: n.Title, NodeType: n.NodeType,
				Reason: "Node has failed; review error and retry or fix output.",
			})
		case "blocked":
			blockedNodes = append(blockedNodes, nodeSuggestion{
				NodeID: n.ID, Title: n.Title, NodeType: n.NodeType,
				Reason: "Node is blocked by unresolved dependencies.",
			})
		case "pending":
			deps := depMap[n.ID]
			allDone := true
			for _, depID := range deps {
				dep, ok := nodeMap[depID]
				if !ok || (dep.Status != "completed" && dep.Status != "skipped") {
					allDone = false
					break
				}
			}
			if allDone {
				nextAvailable = append(nextAvailable, nodeSuggestion{
					NodeID: n.ID, Title: n.Title, NodeType: n.NodeType,
					Reason:                "All dependencies completed; node is ready to execute.",
					RequiredContextLevels: []int{0, 2},
				})
			}
		}
	}

	var pendingCtxReqs int64
	h.Service.DB.Model(&model.ContextRequest{}).Where("workflow_id = ? AND status = ?", workflow.ID, "pending").Count(&pendingCtxReqs)

	qualityGateStatus := "not_checked"
	var latestQG model.QualityGateResult
	if err := h.Service.DB.Where("workflow_id = ?", workflow.ID).Order("ran_at desc").First(&latestQG).Error; err == nil {
		qualityGateStatus = latestQG.Status
	}

	contractRisks := computeContractRisks(h, workflow.ID, nodes)

	recommendedFocus := "workflow_completed"
	summary := "All nodes are completed."
	if len(failedNodes) > 0 {
		recommendedFocus = "fix_failed_node"
		summary = fmt.Sprintf("There are %d failed node(s). Review errors and retry.", len(failedNodes))
	} else if len(blockedNodes) > 0 {
		recommendedFocus = "fix_failed_node"
		summary = fmt.Sprintf("There are %d blocked node(s). Resolve dependency issues.", len(blockedNodes))
	} else if pendingCtxReqs > 0 {
		recommendedFocus = "wait_user_confirmation"
		summary = fmt.Sprintf("There are %d pending context request(s) awaiting approval.", pendingCtxReqs)
	} else if len(nextAvailable) > 0 {
		recommendedFocus = "run_next_pending_node"
		summary = fmt.Sprintf("There are %d executable node(s). Suggested: run '%s' first.", len(nextAvailable), nextAvailable[0].Title)
	} else if qualityGateStatus == "fail" {
		recommendedFocus = "fix_quality_gate_issues"
		summary = "Quality gate has issues. Review and fix before delivery."
	} else if workflow.DeliveryStatus == "not_started" && allNodesCompletedOrSkipped(nodes) {
		recommendedFocus = "package_delivery"
		summary = "All nodes completed. Consider running quality gate and packaging delivery."
	}

	result := gin.H{
		"workflow_id":                workflow.ID,
		"recommended_focus":          recommendedFocus,
		"summary":                    summary,
		"next_available_nodes":       nextAvailable,
		"failed_nodes":               failedNodes,
		"blocked_nodes":              blockedNodes,
		"contract_risks":             contractRisks,
		"quality_gate_status":        qualityGateStatus,
		"delivery_status":            workflow.DeliveryStatus,
		"requires_user_confirmation": pendingCtxReqs > 0,
	}
	response.OK(c, result)
}

func allNodesCompletedOrSkipped(nodes []model.WorkflowNode) bool {
	for _, n := range nodes {
		if n.Status != "completed" && n.Status != "skipped" {
			return false
		}
	}
	return len(nodes) > 0
}

func computeContractRisks(h *Handler, workflowID uint, nodes []model.WorkflowNode) []map[string]interface{} {
	var risks []map[string]interface{}

	for _, n := range nodes {
		if n.ContractCheckStatus == "warning" || n.ContractCheckStatus == "failed" {
			severity := "high"
			if n.ContractCheckStatus == "warning" {
				severity = "medium"
			}
			risk := map[string]interface{}{
				"node_id":    n.ID,
				"node_title": n.Title,
				"risk_type":  "contract_check_" + n.ContractCheckStatus,
				"severity":   severity,
				"summary":    fmt.Sprintf("Node output has contract check status: %s", n.ContractCheckStatus),
				"suggestion": "Review contract check result and fix the node output or request user confirmation.",
			}
			if n.ContractCheckResultJSON != "" {
				var result map[string]interface{}
				if err := json.Unmarshal([]byte(n.ContractCheckResultJSON), &result); err == nil {
					if msg, ok := result["message"].(string); ok && msg != "" {
						risk["summary"] = msg
					}
				}
			}
			risks = append(risks, risk)
		}
	}

	var qgIssues []model.QualityGateIssue
	h.Service.DB.Where("workflow_id = ? AND resolved = ?", workflowID, false).Find(&qgIssues)
	for _, issue := range qgIssues {
		cat := strings.ToLower(issue.Category)
		if strings.Contains(cat, "contract") || strings.Contains(cat, "api_contract") || strings.Contains(cat, "schema") || strings.Contains(cat, "field_mismatch") {
			risks = append(risks, map[string]interface{}{
				"node_id":    nodeIDOrDefault(issue.NodeID),
				"node_title": issue.Title,
				"risk_type":  "quality_gate_" + issue.Category,
				"severity":   issue.Severity,
				"summary":    issue.Description,
				"suggestion": "Fix the contract issue identified by the quality gate.",
			})
		}
	}

	for _, n := range nodes {
		if n.OutputValidationStatus == "failed" {
			risks = append(risks, map[string]interface{}{
				"node_id":    n.ID,
				"node_title": n.Title,
				"risk_type":  "output_validation_failed",
				"severity":   "high",
				"summary":    "Node output validation has failed.",
				"suggestion": "Review and fix the node output before proceeding.",
			})
		}
	}

	var contractLogs []model.ExecutionLog
	h.Service.DB.Where("workflow_id = ? AND (error_message LIKE ? OR error_message LIKE ?)", workflowID, "%contract%", "%Contract%").
		Order("created_at desc").Limit(5).Find(&contractLogs)
	for _, log := range contractLogs {
		if log.NodeID != nil {
			var nodeTitle string
			for _, n := range nodes {
				if n.ID == *log.NodeID {
					nodeTitle = n.Title
					break
				}
			}
			risks = append(risks, map[string]interface{}{
				"node_id":    *log.NodeID,
				"node_title": nodeTitle,
				"risk_type":  "contract_error_in_log",
				"severity":   "medium",
				"summary":    truncateString(log.ErrorMessage, 200),
				"suggestion": "Review the execution log for contract-related errors.",
			})
		}
	}

	if risks == nil {
		return []map[string]interface{}{}
	}
	return risks
}

func nodeIDOrDefault(id *uint) uint {
	if id != nil {
		return *id
	}
	return 0
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// --- External Quality Gate ---

func (h *Handler) ExternalRunQualityGate(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "trigger_quality_gate")
	if !ok {
		return
	}
	result, issues, err := h.Service.QualityGate.RunQualityGate(workflow.ID)
	if err != nil {
		response.Error(c, 500, err.Error())
		return
	}
	h.saveExternalEvent(workflow.ID, nil, "external_quality_gate_ran", fmt.Sprintf("Quality gate ran: %s", result.Status), workflow.ExternalTraceID, nil)
	response.OK(c, gin.H{"result": result, "issues": issues})
}

func (h *Handler) ExternalGetQualityGate(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_state")
	if !ok {
		return
	}
	result, err := h.Service.QualityGate.GetLatestResult(workflow.ID)
	if err != nil {
		response.OK(c, gin.H{"result": nil, "issues": []interface{}{}})
		return
	}
	issues, _ := h.Service.QualityGate.GetIssues(result.ID)
	response.OK(c, gin.H{"result": result, "issues": issues})
}

func (h *Handler) ExternalGetQualityGateIssues(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_state")
	if !ok {
		return
	}
	result, err := h.Service.QualityGate.GetLatestResult(workflow.ID)
	if err != nil {
		response.OK(c, gin.H{"issues": []model.QualityGateIssue{}})
		return
	}
	issues, _ := h.Service.QualityGate.GetIssues(result.ID)
	response.OK(c, gin.H{"issues": issues})
}

// --- External Rollback ---

func (h *Handler) ExternalRollbackNodeOutput(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "write_output")
	if !ok {
		return
	}
	nodeID, _ := paramUint(c, "node_id")
	versionID, _ := paramUint(c, "version_id")
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflow.ID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "node not found")
		return
	}
	var version model.NodeOutputVersion
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND node_id = ?", versionID, workflow.ID, nodeID).First(&version).Error; err != nil {
		response.Error(c, 404, "version not found")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "external rollback"
	}

	saveNodeOutputSnapshot(h, workflow.ID, nodeID, node, 0, &versionID, req.Reason)

	updates := map[string]interface{}{
		"output":                     version.Output,
		"output_summary":             version.OutputSummary,
		"context_digest":             version.ContextDigest,
		"output_origin":              "rollback",
		"contract_check_status":      "not_checked",
		"contract_check_result_json": "",
	}
	h.Service.DB.Model(&node).Updates(updates)

	detail, _ := json.Marshal(map[string]interface{}{
		"version_id": versionID, "version": version.Version, "reason": req.Reason,
	})
	h.saveExternalEvent(workflow.ID, &nodeID, "output_rolled_back",
		fmt.Sprintf("Node output rolled back to version %d", version.Version),
		workflow.ExternalTraceID, detail)
	h.refreshWorkflowProgress(workflow.ID)
	h.Service.DB.First(&node, nodeID)
	response.OK(c, gin.H{"rolled_back": true, "node": node})
}

func (h *Handler) ExternalRollbackArtifact(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, false, "write_artifact")
	if !ok {
		return
	}
	artifactID, _ := paramUint(c, "artifact_id")
	versionID, _ := paramUint(c, "version_id")
	var artifact model.Artifact
	if err := h.Service.DB.Where("workflow_id = ?", workflow.ID).First(&artifact, artifactID).Error; err != nil {
		response.Error(c, 404, "artifact not found")
		return
	}
	var version model.ArtifactVersion
	if err := h.Service.DB.Where("id = ? AND artifact_id = ?", versionID, artifactID).First(&version).Error; err != nil {
		response.Error(c, 404, "version not found")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "external rollback"
	}

	saveArtifactSnapshot(h, artifact, 0, &versionID, req.Reason)

	updates := map[string]interface{}{
		"name":              version.Name,
		"content":           version.Content,
		"content_json":      version.ContentJSON,
		"format":            version.Format,
		"preview_url":       version.PreviewURL,
		"download_url":      version.DownloadURL,
		"validation_status": "not_checked",
	}
	h.Service.DB.Model(&artifact).Updates(updates)

	var nodeID *uint
	if artifact.NodeID != nil {
		nodeID = artifact.NodeID
	}
	detail, _ := json.Marshal(map[string]interface{}{
		"artifact_id": artifactID, "version_id": versionID, "version": version.Version, "reason": req.Reason,
	})
	h.saveExternalEvent(workflow.ID, nodeID, "artifact_rolled_back",
		fmt.Sprintf("Artifact '%s' rolled back to version %d", artifact.Name, version.Version),
		workflow.ExternalTraceID, detail)
	response.OK(c, gin.H{"rolled_back": true, "artifact": artifact})
}

// --- External Delivery Artifacts ---

func (h *Handler) ExternalGetDeliveryArtifacts(c *gin.Context) {
	workflow, ok := h.externalWorkflow(c, true, "read_state")
	if !ok {
		return
	}
	var artifacts []model.Artifact
	h.Service.DB.Where("workflow_id = ?", workflow.ID).Order("created_at asc").Find(&artifacts)
	response.OK(c, gin.H{
		"artifacts":       artifacts,
		"delivery_type":   workflow.DeliveryType,
		"delivery_status": workflow.DeliveryStatus,
		"total":           len(artifacts),
	})
}
