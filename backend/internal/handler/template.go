package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/response"
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (h *Handler) ListTemplates(c *gin.Context) {
	uID := userID(c)
	var items []model.WorkflowTemplate
	// Find built-in templates OR templates belonging to the current user
	h.Service.DB.Where("is_built_in = ? OR user_id = ?", true, uID).Order("is_built_in desc, id asc").Find(&items)
	response.OK(c, items)
}

func (h *Handler) SaveAsTemplate(c *gin.Context) {
	workflowID, _ := paramUint(c, "id")
	uID := userID(c)

	var wf model.Workflow
	if err := h.Service.DB.Where("id = ? AND user_id = ?", workflowID, uID).First(&wf).Error; err != nil {
		response.Error(c, 404, "工作流不存在或无权限")
		return
	}

	var nodes []model.WorkflowNode
	var edges []model.WorkflowEdge
	h.Service.DB.Where("workflow_id = ?", workflowID).Find(&nodes)
	h.Service.DB.Where("workflow_id = ?", workflowID).Find(&edges)

	err := h.Service.DB.Transaction(func(tx *gorm.DB) error {
		tpl := model.WorkflowTemplate{
			UserID:      uID,
			Title:       wf.Title + " (副本)",
			Description: wf.Description,
			Category:    "个人收藏",
			Icon:        "⭐",
			Difficulty:  "intermediate",
			IsBuiltIn:   false,
		}
		if err := tx.Create(&tpl).Error; err != nil {
			return err
		}

		realToTemp := make(map[uint]string)
		for i, n := range nodes {
			tempID := fmt.Sprintf("node_%d", i+1)
			realToTemp[n.ID] = tempID
		}

		for _, n := range nodes {
			parentTempID := ""
			if n.ParentNodeID != nil {
				parentTempID = realToTemp[*n.ParentNodeID]
			}
			tn := model.TemplateNode{
				TemplateID:      tpl.ID,
				TempID:          realToTemp[n.ID],
				ParentTempID:    parentTempID,
				Title:           n.Title,
				Description:     n.Description,
				NodeType:        n.NodeType,
				Level:           n.Level,
				Prompt:          n.Prompt,
				Input:           n.Input,
				DemoOutput:      n.Output,
				OrderIndex:      n.OrderIndex,
				EstimatedTokens: n.EstimatedTokens,
				MaxOnceSolvable: n.MaxOnceSolvable,
			}
			if err := tx.Create(&tn).Error; err != nil {
				return err
			}
		}

		for _, e := range edges {
			te := model.TemplateEdge{
				TemplateID:   tpl.ID,
				SourceTempID: realToTemp[e.SourceNodeID],
				TargetTempID: realToTemp[e.TargetNodeID],
				EdgeType:     e.EdgeType,
			}
			if err := tx.Create(&te).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		response.Error(c, 500, "保存模板失败: "+err.Error())
		return
	}
	response.OK(c, "已成功保存为模板")
}

func (h *Handler) GetTemplate(c *gin.Context) {
	id, _ := paramUint(c, "id")
	var tpl model.WorkflowTemplate
	if err := h.Service.DB.First(&tpl, id).Error; err != nil {
		response.Error(c, 404, "模板不存在")
		return
	}
	var nodes []model.TemplateNode
	var edges []model.TemplateEdge
	h.Service.DB.Where("template_id = ?", id).Order("order_index asc").Find(&nodes)
	h.Service.DB.Where("template_id = ?", id).Find(&edges)
	response.OK(c, gin.H{"template": tpl, "nodes": nodes, "edges": edges})
}

// ImportTemplate creates a real workflow from a template
func (h *Handler) ImportTemplate(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)

	var tpl model.WorkflowTemplate
	if err := h.Service.DB.First(&tpl, id).Error; err != nil {
		response.Error(c, 404, "模板不存在")
		return
	}

	var tplNodes []model.TemplateNode
	var tplEdges []model.TemplateEdge
	h.Service.DB.Where("template_id = ?", id).Order("order_index asc").Find(&tplNodes)
	h.Service.DB.Where("template_id = ?", id).Find(&tplEdges)

	// Check if demo mode requested
	var req struct {
		DemoMode bool `json:"demo_mode"`
	}
	_ = c.ShouldBindJSON(&req)

	// Create workflow
	wf := model.Workflow{
		UserID:              uID,
		Title:               tpl.Title,
		Description:         tpl.Description,
		OriginalRequirement: fmt.Sprintf("[模板导入] %s", tpl.Description),
		Status:              "pending",
	}
	if req.DemoMode {
		wf.Status = "completed"
		wf.Progress = 100
	}
	if err := h.Service.DB.Create(&wf).Error; err != nil {
		response.Error(c, 500, err.Error())
		return
	}

	// Map temp_id -> real node id
	tempToReal := make(map[string]uint)
	xBase, yBase := 80.0, 60.0

	for i, tn := range tplNodes {
		status := "pending"
		output := ""
		if req.DemoMode {
			status = "completed"
			output = tn.DemoOutput
		}
		node := model.WorkflowNode{
			WorkflowID:      wf.ID,
			Title:           tn.Title,
			Description:     tn.Description,
			NodeType:        tn.NodeType,
			Level:           tn.Level,
			Status:          status,
			Prompt:          tn.Prompt,
			Input:           tn.Input,
			Output:          output,
			DemoOutput:      tn.DemoOutput,
			XPosition:       xBase + float64(i%3)*280,
			YPosition:       yBase + float64(i/3)*180,
			OrderIndex:      tn.OrderIndex,
			EstimatedTokens: tn.EstimatedTokens,
			MaxOnceSolvable: tn.MaxOnceSolvable,
		}
		if tn.ParentTempID != "" {
			if pid, ok := tempToReal[tn.ParentTempID]; ok {
				node.ParentNodeID = &pid
			}
		}
		h.Service.DB.Create(&node)
		tempToReal[tn.TempID] = node.ID
	}

	// Create edges
	for _, te := range tplEdges {
		srcID, srcOK := tempToReal[te.SourceTempID]
		tgtID, tgtOK := tempToReal[te.TargetTempID]
		if srcOK && tgtOK {
			h.Service.DB.Create(&model.WorkflowEdge{
				WorkflowID:   wf.ID,
				SourceNodeID: srcID,
				TargetNodeID: tgtID,
				EdgeType:     te.EdgeType,
			})
		}
	}

	// Return full detail
	var nodes []model.WorkflowNode
	var edges []model.WorkflowEdge
	h.Service.DB.Where("workflow_id = ?", wf.ID).Order("order_index asc").Find(&nodes)
	h.Service.DB.Where("workflow_id = ?", wf.ID).Find(&edges)
	response.OK(c, gin.H{"workflow": wf, "nodes": nodes, "edges": edges})
}

func (h *Handler) DeleteTemplate(c *gin.Context) {
	id, _ := paramUint(c, "id")
	uID := userID(c)

	var tpl model.WorkflowTemplate
	if err := h.Service.DB.Where("id = ? AND user_id = ?", id, uID).First(&tpl).Error; err != nil {
		response.Error(c, 404, "模板不存在或无权限删除内置模板")
		return
	}

	err := h.Service.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("template_id = ?", id).Delete(&model.TemplateNode{}).Error; err != nil {
			return err
		}
		if err := tx.Where("template_id = ?", id).Delete(&model.TemplateEdge{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&tpl).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		response.Error(c, 500, "删除失败: "+err.Error())
		return
	}
	response.OK(c, "删除成功")
}
