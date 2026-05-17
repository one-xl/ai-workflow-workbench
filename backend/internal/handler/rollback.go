package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// --- Node Output Version ---

func (h *Handler) ListNodeOutputVersions(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "节点不存在")
		return
	}
	var versions []model.NodeOutputVersion
	h.Service.DB.Where("workflow_id = ? AND node_id = ?", workflowID, nodeID).Order("version desc").Find(&versions)
	response.OK(c, versions)
}

func (h *Handler) RollbackNodeOutput(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")
	versionID, _ := paramUint(c, "version_id")
	var node model.WorkflowNode
	if err := h.Service.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		response.Error(c, 404, "节点不存在")
		return
	}
	var version model.NodeOutputVersion
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND node_id = ?", versionID, workflowID, nodeID).First(&version).Error; err != nil {
		response.Error(c, 404, "版本不存在")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "manual rollback"
	}

	// Save current state as a new version before rolling back
	saveNodeOutputSnapshot(h, workflowID, nodeID, node, 0, &versionID, req.Reason)

	// Rollback: restore the target version's output onto the node
	updates := map[string]interface{}{
		"output":         version.Output,
		"output_summary": version.OutputSummary,
		"context_digest": version.ContextDigest,
		"output_origin":  "rollback",
		"contract_check_status": "not_checked",
		"contract_check_result_json": "",
	}
	h.Service.DB.Model(&node).Updates(updates)

	// Audit event
	detail, _ := json.Marshal(map[string]interface{}{
		"version_id":    versionID,
		"version":       version.Version,
		"restored_from": version.RestoredFrom,
		"reason":        req.Reason,
	})
	h.saveExternalEvent(workflowID, &nodeID, "output_rolled_back",
		fmt.Sprintf("Node output rolled back to version %d", version.Version),
		version.ExternalTraceID, detail)

	// Refresh workflow progress
	h.refreshWorkflowProgress(workflowID)

	// Reload and return updated node
	h.Service.DB.First(&node, nodeID)
	response.OK(c, gin.H{"rolled_back": true, "node": node})
}

// --- Artifact Version ---

func (h *Handler) ListArtifactVersions(c *gin.Context) {
	artifactID, _ := paramUint(c, "artifact_id")
	var artifact model.Artifact
	if err := h.Service.DB.First(&artifact, artifactID).Error; err != nil {
		response.Error(c, 404, "成果资产不存在")
		return
	}
	var versions []model.ArtifactVersion
	h.Service.DB.Where("artifact_id = ?", artifactID).Order("version desc").Find(&versions)
	response.OK(c, versions)
}

func (h *Handler) RollbackArtifact(c *gin.Context) {
	artifactID, _ := paramUint(c, "artifact_id")
	versionID, _ := paramUint(c, "version_id")
	var artifact model.Artifact
	if err := h.Service.DB.First(&artifact, artifactID).Error; err != nil {
		response.Error(c, 404, "成果资产不存在")
		return
	}
	var version model.ArtifactVersion
	if err := h.Service.DB.Where("id = ? AND artifact_id = ?", versionID, artifactID).First(&version).Error; err != nil {
		response.Error(c, 404, "版本不存在")
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	_ = c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "manual rollback"
	}

	// Save current artifact state as a new version before rolling back
	saveArtifactSnapshot(h, artifact, 0, &versionID, req.Reason)

	// Rollback: restore the target version's content onto the artifact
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

	// Audit event
	var nodeID *uint
	if artifact.NodeID != nil {
		nodeID = artifact.NodeID
	}
	detail, _ := json.Marshal(map[string]interface{}{
		"artifact_id":     artifactID,
		"version_id":      versionID,
		"version":         version.Version,
		"restored_from":   version.RestoredFrom,
		"reason":          req.Reason,
	})
	h.saveExternalEvent(artifact.WorkflowID, nodeID, "artifact_rolled_back",
		fmt.Sprintf("Artifact '%s' rolled back to version %d", artifact.Name, version.Version),
		version.ExternalTraceID, detail)

	response.OK(c, gin.H{"rolled_back": true, "artifact": artifact})
}

// --- Snapshot helpers ---

func saveNodeOutputSnapshot(h *Handler, workflowID, nodeID uint, node model.WorkflowNode, versionOverride int, restoredFrom *uint, reason string) {
	var maxVersion int
	h.Service.DB.Model(&model.NodeOutputVersion{}).
		Where("workflow_id = ? AND node_id = ?", workflowID, nodeID).
		Select("COALESCE(MAX(version), 0)").Scan(&maxVersion)
	version := maxVersion + 1
	if versionOverride > 0 {
		version = versionOverride
	}
	h.Service.DB.Create(&model.NodeOutputVersion{
		WorkflowID:      workflowID,
		NodeID:          nodeID,
		Version:         version,
		Output:          node.Output,
		OutputSummary:   node.OutputSummary,
		ContextDigest:   node.ContextDigest,
		ExecutorType:    node.ExecutorType,
		GeneratedBy:     node.GeneratedBy,
		OutputOrigin:    node.OutputOrigin,
		ExternalTraceID: node.ExternalTraceID,
		RestoredFrom:    restoredFrom,
		RestoreReason:   reason,
	})
}

func saveArtifactSnapshot(h *Handler, artifact model.Artifact, versionOverride int, restoredFrom *uint, reason string) {
	var maxVersion int
	h.Service.DB.Model(&model.ArtifactVersion{}).
		Where("artifact_id = ?", artifact.ID).
		Select("COALESCE(MAX(version), 0)").Scan(&maxVersion)
	version := maxVersion + 1
	if versionOverride > 0 {
		version = versionOverride
	}
	h.Service.DB.Create(&model.ArtifactVersion{
		WorkflowID:      artifact.WorkflowID,
		ArtifactID:      artifact.ID,
		NodeID:          artifact.NodeID,
		Version:         version,
		Name:            artifact.Name,
		ArtifactType:    artifact.ArtifactType,
		Content:         artifact.Content,
		ContentJSON:     artifact.ContentJSON,
		Format:          artifact.Format,
		Source:          artifact.Source,
		GeneratedBy:     artifact.GeneratedBy,
		ExecutorType:    artifact.ExecutorType,
		PreviewURL:      artifact.PreviewURL,
		DownloadURL:     artifact.DownloadURL,
		ExternalTraceID: artifact.ExternalTraceID,
		ValidationStatus: artifact.ValidationStatus,
		RestoredFrom:    restoredFrom,
		RestoreReason:   reason,
	})
}
