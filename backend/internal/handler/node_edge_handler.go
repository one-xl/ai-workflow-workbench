package handler

import (
	"encoding/json"
	"fmt"
	"time"

	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/realtime"
	"ai-workflow-workbench/backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// --- Node Deletion ---

type DeleteNodeRequest struct {
	DeleteMode string `json:"delete_mode"`
	Reason     string `json:"reason"`
	Force      bool   `json:"force"`
}

type AffectedNode struct {
	NodeID uint   `json:"node_id"`
	Title  string `json:"title"`
	Effect string `json:"effect"`
}

type DeleteNodeResponse struct {
	DeletedNodeID          uint            `json:"deleted_node_id"`
	AffectedDownstream     []AffectedNode  `json:"affected_downstream_nodes"`
	RemovedEdgeIDs         []uint          `json:"removed_edges"`
	Warnings               []string        `json:"warnings"`
}

func (h *Handler) DeleteNode(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")

	var req DeleteNodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		req.DeleteMode = "delete_and_mark_downstream_dirty"
	}
	if req.DeleteMode == "" {
		req.DeleteMode = "delete_and_mark_downstream_dirty"
	}

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	var node model.WorkflowNode
	if err := h.Service.DB.Where("id = ? AND workflow_id = ?", nodeID, workflowID).First(&node).Error; err != nil {
		response.Error(c, 404, "Node not found")
		return
	}

	if node.DeletedAt != nil {
		response.Error(c, 400, "Node already deleted")
		return
	}

	if workflow.DeliveryStatus == "packaged" || workflow.DeliveryStatus == "delivered" {
		if !req.Force {
			response.Error(c, 409, "Workflow already delivered. Use force=true to delete.")
			return
		}
	}

	// Find downstream nodes (edges where this node is source)
	var outgoingEdges []model.WorkflowEdge
	h.Service.DB.Where("source_node_id = ? AND workflow_id = ? AND deleted_at IS NULL", nodeID, workflowID).Find(&outgoingEdges)

	// Find upstream nodes (edges where this node is target)
	var incomingEdges []model.WorkflowEdge
	h.Service.DB.Where("target_node_id = ? AND workflow_id = ? AND deleted_at IS NULL", nodeID, workflowID).Find(&incomingEdges)

	downstreamMap := map[uint]bool{}
	for _, e := range outgoingEdges {
		downstreamMap[e.TargetNodeID] = true
	}

	affected := []AffectedNode{}
	removedEdgeIDs := []uint{}
	warnings := []string{}

	now := time.Now()

	switch req.DeleteMode {
	case "disable_node":
		h.Service.DB.Model(&node).Updates(map[string]interface{}{
			"disabled_at":   now,
			"delete_reason": req.Reason,
		})
		warnings = append(warnings, "节点已禁用，未删除")

	case "delete_node_and_edges":
		h.Service.DB.Model(&node).Updates(map[string]interface{}{
			"deleted_at":    now,
			"delete_reason": req.Reason,
		})
		for _, e := range outgoingEdges {
			removedEdgeIDs = append(removedEdgeIDs, e.ID)
			h.Service.DB.Model(&e).Updates(map[string]interface{}{"deleted_at": now, "status": "disabled"})
		}
		for _, e := range incomingEdges {
			removedEdgeIDs = append(removedEdgeIDs, e.ID)
			h.Service.DB.Model(&e).Updates(map[string]interface{}{"deleted_at": now, "status": "disabled"})
		}
		for did := range downstreamMap {
			var dNode model.WorkflowNode
			if err := h.Service.DB.First(&dNode, did).Error; err == nil && dNode.DeletedAt == nil {
				h.Service.DB.Model(&dNode).Updates(map[string]interface{}{
					"input_dirty":              true,
					"dirty_reason":             fmt.Sprintf("上游节点 '%s' 已删除", node.Title),
					"output_validation_status": "needs_recheck",
				})
				affected = append(affected, AffectedNode{NodeID: did, Title: dNode.Title, Effect: "input_dirty"})
			}
		}
		warnings = append(warnings, fmt.Sprintf("已删除节点和 %d 条连线", len(removedEdgeIDs)))

	default: // delete_and_mark_downstream_dirty
		h.Service.DB.Model(&node).Updates(map[string]interface{}{
			"deleted_at":    now,
			"delete_reason": req.Reason,
		})
		for _, e := range outgoingEdges {
			removedEdgeIDs = append(removedEdgeIDs, e.ID)
			h.Service.DB.Model(&e).Updates(map[string]interface{}{"deleted_at": now, "status": "disabled"})
		}
		for _, e := range incomingEdges {
			removedEdgeIDs = append(removedEdgeIDs, e.ID)
			h.Service.DB.Model(&e).Updates(map[string]interface{}{"deleted_at": now, "status": "disabled"})
		}
		for did := range downstreamMap {
			var dNode model.WorkflowNode
			if err := h.Service.DB.First(&dNode, did).Error; err == nil && dNode.DeletedAt == nil {
				h.Service.DB.Model(&dNode).Updates(map[string]interface{}{
					"input_dirty":              true,
					"dirty_reason":             fmt.Sprintf("上游节点 '%s' 已删除", node.Title),
					"output_validation_status": "needs_recheck",
				})
				affected = append(affected, AffectedNode{NodeID: did, Title: dNode.Title, Effect: "input_dirty"})
			}
		}
		if len(affected) > 0 {
			warnings = append(warnings, fmt.Sprintf("%d 个下游节点标记为需要重新检查", len(affected)))
		}
	}

	execLog := model.ExecutionLog{
		WorkflowID: workflowID,
		NodeID:     &nodeID,
		Status:     "node_deleted",
		Source:     "web_ui",
		ErrorMessage: fmt.Sprintf("mode=%s reason=%s", req.DeleteMode, req.Reason),
	}
	h.Service.DB.Create(&execLog)

	h.saveExternalEventWithAgent(workflowID, &nodeID, "node_deleted",
		fmt.Sprintf("节点 '%s' 已删除 (%s)", node.Title, req.DeleteMode),
		"", 0, "", "", "", "info", nil)

	h.refreshWorkflowProgress(workflowID)
	h.Service.Events.Publish(workflowID, realtime.Event{Type: "node_deleted", Data: gin.H{"node_id": nodeID}})
	h.Service.Events.Publish(workflowID, realtime.Event{Type: "workflow", Data: gin.H{"refresh": true}})

	response.OK(c, DeleteNodeResponse{
		DeletedNodeID:      nodeID,
		AffectedDownstream: affected,
		RemovedEdgeIDs:     removedEdgeIDs,
		Warnings:           warnings,
	})
}

// --- Edge CRUD ---

type CreateEdgeRequest struct {
	SourceNodeID    uint                   `json:"source_node_id" binding:"required"`
	TargetNodeID    uint                   `json:"target_node_id" binding:"required"`
	EdgeType        string                 `json:"edge_type"`
	Required        *bool                  `json:"required"`
	DataMapping     map[string]interface{} `json:"data_mapping"`
}

func (h *Handler) CreateEdge(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")

	var req CreateEdgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, "source_node_id and target_node_id are required")
		return
	}

	if req.SourceNodeID == req.TargetNodeID {
		response.Error(c, 400, "Self-loop not allowed")
		return
	}

	var workflow model.Workflow
	if err := h.Service.DB.First(&workflow, workflowID).Error; err != nil {
		response.Error(c, 404, "Workflow not found")
		return
	}

	var sourceNode, targetNode model.WorkflowNode
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND deleted_at IS NULL", req.SourceNodeID, workflowID).First(&sourceNode).Error; err != nil {
		response.Error(c, 404, "Source node not found")
		return
	}
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND deleted_at IS NULL", req.TargetNodeID, workflowID).First(&targetNode).Error; err != nil {
		response.Error(c, 404, "Target node not found")
		return
	}

	edgeType := req.EdgeType
	if edgeType == "" {
		edgeType = "data_dependency"
	}
	validTypes := map[string]bool{
		"data_dependency": true, "control_dependency": true, "artifact_dependency": true,
		"contract_dependency": true, "context_dependency": true, "quality_dependency": true,
	}
	if !validTypes[edgeType] {
		response.Error(c, 400, "Invalid edge_type")
		return
	}

	required := true
	if req.Required != nil {
		required = *req.Required
	}

	dataMappingJSON := ""
	if req.DataMapping != nil {
		b, _ := json.Marshal(req.DataMapping)
		dataMappingJSON = string(b)
	}

	// Cycle detection: temporarily add this edge and check DAG
	var allNodes []model.WorkflowNode
	h.Service.DB.Where("workflow_id = ? AND deleted_at IS NULL", workflowID).Find(&allNodes)
	var allEdges []model.WorkflowEdge
	h.Service.DB.Where("workflow_id = ? AND deleted_at IS NULL", workflowID).Find(&allEdges)

	if wouldCreateCycle(allEdges, req.SourceNodeID, req.TargetNodeID) {
		response.Error(c, 400, "cycle_detected: 该连线会造成循环依赖")
		return
	}

	edge := model.WorkflowEdge{
		WorkflowID:      workflowID,
		SourceNodeID:    req.SourceNodeID,
		TargetNodeID:    req.TargetNodeID,
		EdgeType:        edgeType,
		DataMappingJSON: dataMappingJSON,
		Required:        required,
		Status:          "active",
	}
	if err := h.Service.DB.Create(&edge).Error; err != nil {
		response.Error(c, 500, "Failed to create edge: "+err.Error())
		return
	}

	h.Service.DB.Model(&targetNode).Updates(map[string]interface{}{
		"input_dirty":  true,
		"dirty_reason": "新增上游依赖",
	})

	h.Service.Events.Publish(workflowID, realtime.Event{Type: "edge_created", Data: edge})

	response.OK(c, edge)
}

func (h *Handler) GetEdge(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	edgeID, _ := paramUint(c, "edge_id")

	var edge model.WorkflowEdge
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND deleted_at IS NULL", edgeID, workflowID).First(&edge).Error; err != nil {
		response.Error(c, 404, "Edge not found")
		return
	}
	response.OK(c, edge)
}

func (h *Handler) UpdateEdge(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	edgeID, _ := paramUint(c, "edge_id")

	var edge model.WorkflowEdge
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND deleted_at IS NULL", edgeID, workflowID).First(&edge).Error; err != nil {
		response.Error(c, 404, "Edge not found")
		return
	}

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, 400, err.Error())
		return
	}

	updates := map[string]interface{}{}
	if v, ok := req["edge_type"]; ok {
		validTypes := map[string]bool{
			"data_dependency": true, "control_dependency": true, "artifact_dependency": true,
			"contract_dependency": true, "context_dependency": true, "quality_dependency": true,
		}
		if s, ok := v.(string); ok && validTypes[s] {
			updates["edge_type"] = s
		}
	}
	if v, ok := req["required"]; ok {
		updates["required"] = v
	}
	if v, ok := req["status"]; ok {
		updates["status"] = v
	}
	if v, ok := req["data_mapping"]; ok {
		if m, ok := v.(map[string]interface{}); ok {
			b, _ := json.Marshal(m)
			updates["data_mapping_json"] = string(b)
		}
	}

	if len(updates) > 0 {
		updates["updated_at"] = time.Now()
		h.Service.DB.Model(&edge).Updates(updates)
	}

	if req["required"] != nil || req["edge_type"] != nil {
		h.Service.DB.Model(&model.WorkflowNode{}).Where("id = ? AND workflow_id = ?", edge.TargetNodeID, workflowID).Updates(map[string]interface{}{
			"input_dirty":  true,
			"dirty_reason": "上游依赖已修改",
		})
	}

	h.Service.DB.First(&edge, edge.ID)
	h.Service.Events.Publish(workflowID, realtime.Event{Type: "edge_updated", Data: edge})
	response.OK(c, edge)
}

func (h *Handler) DeleteEdge(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	edgeID, _ := paramUint(c, "edge_id")

	var edge model.WorkflowEdge
	if err := h.Service.DB.Where("id = ? AND workflow_id = ? AND deleted_at IS NULL", edgeID, workflowID).First(&edge).Error; err != nil {
		response.Error(c, 404, "Edge not found")
		return
	}

	now := time.Now()
	h.Service.DB.Model(&edge).Updates(map[string]interface{}{"deleted_at": now, "status": "disabled"})

	if edge.Required {
		h.Service.DB.Model(&model.WorkflowNode{}).Where("id = ? AND workflow_id = ?", edge.TargetNodeID, workflowID).Updates(map[string]interface{}{
			"input_dirty":              true,
			"dirty_reason":             "必需的上游依赖已断开",
			"output_validation_status": "needs_recheck",
		})
	}

	h.Service.Events.Publish(workflowID, realtime.Event{Type: "edge_deleted", Data: gin.H{"edge_id": edgeID}})
	response.OK(c, gin.H{"deleted_edge_id": edgeID, "target_node_id": edge.TargetNodeID})
}

func (h *Handler) ListEdges(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	var edges []model.WorkflowEdge
	h.Service.DB.Where("workflow_id = ? AND deleted_at IS NULL", workflowID).Find(&edges)
	response.OK(c, edges)
}

// --- Node Input Sources ---

func (h *Handler) ListNodeInputs(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	nodeID, _ := paramUint(c, "node_id")

	var node model.WorkflowNode
	if err := h.Service.DB.Where("id = ? AND workflow_id = ?", nodeID, workflowID).First(&node).Error; err != nil {
		response.Error(c, 404, "Node not found")
		return
	}

	var incomingEdges []model.WorkflowEdge
	h.Service.DB.Where("target_node_id = ? AND workflow_id = ? AND deleted_at IS NULL", nodeID, workflowID).Find(&incomingEdges)

	type InputSource struct {
		EdgeID        uint   `json:"edge_id"`
		SourceNodeID  uint   `json:"source_node_id"`
		SourceTitle   string `json:"source_title"`
		SourceStatus  string `json:"source_status"`
		EdgeType      string `json:"edge_type"`
		Required      bool   `json:"required"`
		EdgeStatus    string `json:"edge_status"`
		MappingJSON   string `json:"data_mapping_json"`
	}

	sources := []InputSource{}
	for _, e := range incomingEdges {
		var srcNode model.WorkflowNode
		h.Service.DB.First(&srcNode, e.SourceNodeID)
		sources = append(sources, InputSource{
			EdgeID:       e.ID,
			SourceNodeID: e.SourceNodeID,
			SourceTitle:  srcNode.Title,
			SourceStatus: srcNode.Status,
			EdgeType:     e.EdgeType,
			Required:     e.Required,
			EdgeStatus:   e.Status,
			MappingJSON:  e.DataMappingJSON,
		})
	}

	var snapshots []model.NodeInputSnapshot
	h.Service.DB.Where("node_id = ? AND workflow_id = ?", nodeID, workflowID).Order("created_at DESC").Limit(20).Find(&snapshots)

	response.OK(c, gin.H{
		"node_id":       nodeID,
		"input_dirty":   node.InputDirty,
		"dirty_reason":  node.DirtyReason,
		"blocked_reason": node.BlockedReason,
		"incoming_edges": sources,
		"snapshots":     snapshots,
	})
}

// --- DAG Cycle Detection ---

func wouldCreateCycle(edges []model.WorkflowEdge, newSource, newTarget uint) bool {
	adj := map[uint][]uint{}
	for _, e := range edges {
		adj[e.SourceNodeID] = append(adj[e.SourceNodeID], e.TargetNodeID)
	}
	adj[newSource] = append(adj[newSource], newTarget)

	inDegree := map[uint]int{}
	visited := map[uint]bool{}
	for src, targets := range adj {
		if !visited[src] {
			visited[src] = true
		}
		for _, t := range targets {
			if !visited[t] {
				visited[t] = true
			}
			inDegree[t]++
		}
	}

	queue := []uint{}
	for nodeID := range visited {
		if inDegree[nodeID] == 0 {
			queue = append(queue, nodeID)
		}
	}

	count := 0
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		count++
		for _, next := range adj[n] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	return count != len(visited)
}

// --- Dependency Check for Node Execution ---

func (h *Handler) CheckNodeDependencies(workflowID, nodeID uint) (blocked bool, reason string) {
	var targetNode model.WorkflowNode
	if err := h.Service.DB.First(&targetNode, nodeID).Error; err != nil {
		return true, "节点不存在"
	}

	var incomingEdges []model.WorkflowEdge
	h.Service.DB.Where("target_node_id = ? AND workflow_id = ? AND deleted_at IS NULL AND status = ?", nodeID, workflowID, "active").Find(&incomingEdges)

	for _, edge := range incomingEdges {
		if !edge.Required {
			continue
		}
		var sourceNode model.WorkflowNode
		if err := h.Service.DB.First(&sourceNode, edge.SourceNodeID).Error; err != nil {
			continue
		}
		if sourceNode.DeletedAt != nil {
			return true, fmt.Sprintf("上游节点 '%s' 已删除", sourceNode.Title)
		}
		if sourceNode.Status == "failed" || sourceNode.Status == "blocked" {
			return true, fmt.Sprintf("上游节点 '%s' 状态为 %s，无法获取输入", sourceNode.Title, sourceNode.Status)
		}
		if sourceNode.Status == "pending" {
			return true, fmt.Sprintf("等待上游节点 '%s' 完成", sourceNode.Title)
		}
		if edge.Status == "broken" {
			return true, fmt.Sprintf("依赖连线已断开 (edge %d)", edge.ID)
		}
	}

	if targetNode.InputDirty {
		return true, fmt.Sprintf("输入已变更: %s", targetNode.DirtyReason)
	}

	return false, ""
}

// CollectNodeInputs gathers upstream outputs for a node before execution
func (h *Handler) CollectNodeInputs(workflowID, nodeID uint) {
	var incomingEdges []model.WorkflowEdge
	h.Service.DB.Where("target_node_id = ? AND workflow_id = ? AND deleted_at IS NULL AND status = ?", nodeID, workflowID, "active").Find(&incomingEdges)

	for _, edge := range incomingEdges {
		var sourceNode model.WorkflowNode
		if err := h.Service.DB.First(&sourceNode, edge.SourceNodeID).Error; err != nil {
			continue
		}

		inputType := edge.EdgeType
		inputKey := "dependency_context"
		inputSummary := ""

		switch edge.EdgeType {
		case "data_dependency":
			inputSummary = sourceNode.OutputSummary
			if inputSummary == "" && sourceNode.Output != "" {
				if len(sourceNode.Output) > 200 {
					inputSummary = sourceNode.Output[:200] + "..."
				} else {
					inputSummary = sourceNode.Output
				}
			}
		case "artifact_dependency":
			inputSummary = fmt.Sprintf("来自节点 '%s' 的产物", sourceNode.Title)
		case "contract_dependency":
			inputSummary = sourceNode.ContractCheckResultJSON
		case "context_dependency":
			inputSummary = sourceNode.ContextDigest
		case "quality_dependency":
			inputSummary = fmt.Sprintf("来自节点 '%s' 的质量结果", sourceNode.Title)
		default:
			inputSummary = sourceNode.OutputSummary
		}

		snapshot := model.NodeInputSnapshot{
			WorkflowID:       workflowID,
			NodeID:           nodeID,
			SourceNodeID:     edge.SourceNodeID,
			EdgeID:           edge.ID,
			InputType:        inputType,
			InputKey:         inputKey,
			InputSummary:     inputSummary,
			InputPayloadJSON: "",
		}
		h.Service.DB.Create(&snapshot)
	}
}
