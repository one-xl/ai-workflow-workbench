package service

import (
	"ai-workflow-workbench/backend/internal/model"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"strings"
)

type ContextDisclosureService struct {
	DB *gorm.DB
}

func NewContextDisclosureService(db *gorm.DB) *ContextDisclosureService {
	return &ContextDisclosureService{DB: db}
}

func (s *ContextDisclosureService) BuildMinimalContextPack(workflowID, nodeID uint) (map[string]interface{}, error) {
	var workflow model.Workflow
	if err := s.DB.First(&workflow, workflowID).Error; err != nil {
		return nil, err
	}
	var node model.WorkflowNode
	if err := s.DB.First(&node, nodeID).Error; err != nil {
		return nil, err
	}

	// 1. Dependency outputs summary
	var dependencySummaries []string
	var edges []model.WorkflowEdge
	s.DB.Where("workflow_id = ? AND target_node_id = ?", workflowID, nodeID).Find(&edges)
	for _, edge := range edges {
		var dep model.WorkflowNode
		if err := s.DB.First(&dep, edge.SourceNodeID).Error; err == nil && dep.OutputSummary != "" {
			dependencySummaries = append(dependencySummaries, dep.OutputSummary)
		}
	}

	// 2. Related locked contract markers (don't expand)
	var lockedCount int64
	s.DB.Model(&model.ProjectContext{}).Where("workflow_id = ? AND is_locked = ?", workflowID, true).Count(&lockedCount)

	// 3. Naming rules (minimal)
	namingRules := s.getRelevantContexts(workflowID, nodeID, "naming_rule", 0, 8)

	pack := map[string]interface{}{
		"level": 0,
		"workflow_info": map[string]interface{}{
			"title":       workflow.Title,
			"description": workflow.Description,
		},
		"current_node": map[string]interface{}{
			"title":       node.Title,
			"node_type":   node.NodeType,
			"input":       node.Input,
			"description": node.Description,
		},
		"dependency_outputs_summary": dependencySummaries,
		"locked_contracts_available": lockedCount > 0,
		"naming_rules":               s.summarizeContexts(namingRules, 0),
	}

	return pack, nil
}

func (s *ContextDisclosureService) BuildContextPackByLevel(workflowID, nodeID uint, level int, params map[string]interface{}) (map[string]interface{}, error) {
	switch level {
	case 0:
		return s.BuildMinimalContextPack(workflowID, nodeID)
	case 1:
		return s.buildLevel1Pack(workflowID, nodeID)
	case 2:
		targetKey, _ := params["target_key"].(string)
		targetModule, _ := params["target_module"].(string)
		return s.buildLevel2Pack(workflowID, nodeID, targetKey, targetModule)
	case 3:
		depNodeID, _ := params["dependency_node_id"].(float64)
		return s.buildLevel3Pack(workflowID, nodeID, uint(depNodeID))
	case 4:
		return s.buildLevel4Pack(workflowID, nodeID)
	default:
		return nil, errors.New("invalid disclosure level")
	}
}

func (s *ContextDisclosureService) RequestMoreContext(workflowID, nodeID uint, req model.ContextRequest) (map[string]interface{}, error) {
	req.WorkflowID = workflowID
	req.NodeID = nodeID
	req.Status = "pending"

	// Automatic approval rules
	var node model.WorkflowNode
	s.DB.First(&node, nodeID)

	allowed := false
	reason := ""

	if req.TargetLevel == 1 {
		allowed = true
	} else if req.TargetLevel == 2 {
		// Code generation nodes can access Level 2
		if strings.Contains(node.NodeType, "code") || strings.Contains(node.NodeType, "api") || strings.Contains(node.NodeType, "database") {
			allowed = true
		} else {
			reason = "Only technical generation nodes can access Level 2 details"
		}
	} else if req.TargetLevel == 3 {
		allowed = true // Dependencies are generally safe if requested specifically
	} else if req.TargetLevel == 4 {
		if node.NodeType == "contract_check" {
			allowed = true
		} else {
			reason = "Level 4 is reserved for contract check nodes or manual audit"
		}
	}

	if allowed {
		req.Status = "fulfilled"
	} else {
		req.Status = "rejected"
	}

	if err := s.DB.Create(&req).Error; err != nil {
		return nil, err
	}

	if req.Status == "fulfilled" {
		params := map[string]interface{}{
			"target_key":         req.TargetKey,
			"target_module":      req.TargetModule,
			"dependency_node_id": float64(0), // Would need more logic if it's node id
		}
		// Try to parse target_key as node id if it's level 3
		if req.TargetLevel == 3 {
			var depID uint
			fmt.Sscanf(req.TargetKey, "%d", &depID)
			params["dependency_node_id"] = float64(depID)
		}

		pack, err := s.BuildContextPackByLevel(workflowID, nodeID, req.TargetLevel, params)
		if err != nil {
			return nil, err
		}
		s.LogDisclosure(workflowID, nodeID, 0, "Request fulfilled: "+req.Reason, "orchestrator")
		return pack, nil
	}

	return nil, errors.New("request rejected: " + reason)
}

func (s *ContextDisclosureService) LogDisclosure(workflowID, nodeID, contextID uint, reason, requestedBy string) {
	log := model.ContextDisclosureLog{
		WorkflowID:       workflowID,
		NodeID:           nodeID,
		ContextID:        contextID,
		DisclosureReason: reason,
		RequestedBy:      requestedBy,
	}
	s.DB.Create(&log)
}

func (s *ContextDisclosureService) buildLevel1Pack(workflowID, nodeID uint) (map[string]interface{}, error) {
	contracts := s.getRelevantContexts(workflowID, nodeID, "api_contract", 1, 10)
	dbSchemas := s.getRelevantContexts(workflowID, nodeID, "database_schema", 1, 10)
	
	return map[string]interface{}{
		"level": 1,
		"api_contracts_summary": s.summarizeContexts(contracts, 1),
		"database_schemas_summary": s.summarizeContexts(dbSchemas, 1),
		"forbidden_changes": []string{
			"API 请求方法", "API 路径", "请求字段名", "响应字段名",
			"数据库表名", "数据库字段名", "已定义结构体名称", "统一响应格式",
		},
	}, nil
}

func (s *ContextDisclosureService) buildLevel2Pack(workflowID, nodeID uint, targetKey, targetModule string) (map[string]interface{}, error) {
	query := s.DB.Where("workflow_id = ?", workflowID)
	if targetKey != "" {
		query = query.Where("key = ?", targetKey)
	}
	if targetModule != "" {
		query = query.Where("module = ?", targetModule)
	}

	var contexts []model.ProjectContext
	query.Find(&contexts)

	return map[string]interface{}{
		"level": 2,
		"details": s.summarizeContexts(contexts, 2),
	}, nil
}

func (s *ContextDisclosureService) buildLevel3Pack(workflowID, nodeID, depNodeID uint) (map[string]interface{}, error) {
	var depNode model.WorkflowNode
	if err := s.DB.First(&depNode, depNodeID).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"level": 3,
		"dependency_node": map[string]interface{}{
			"id":             depNode.ID,
			"title":          depNode.Title,
			"output":         s.maskSensitiveInfo(depNode.Output),
			"output_summary": depNode.OutputSummary,
		},
	}, nil
}

func (s *ContextDisclosureService) buildLevel4Pack(workflowID, nodeID uint) (map[string]interface{}, error) {
	var contexts []model.ProjectContext
	s.DB.Where("workflow_id = ?", workflowID).Find(&contexts)

	return map[string]interface{}{
		"level": 4,
		"full_context": s.summarizeContexts(contexts, 4),
	}, nil
}

func (s *ContextDisclosureService) getRelevantContexts(workflowID, nodeID uint, ctxType string, minLevel, limit int) []model.ProjectContext {
	var contexts []model.ProjectContext
	s.DB.Where("workflow_id = ? AND context_type = ? AND disclosure_level >= ?", workflowID, ctxType, minLevel).
		Order("is_locked desc, importance desc, updated_at desc").
		Limit(limit).
		Find(&contexts)
	return contexts
}

func (s *ContextDisclosureService) summarizeContexts(contexts []model.ProjectContext, level int) []interface{} {
	result := make([]interface{}, 0, len(contexts))
	for _, ctx := range contexts {
		item := map[string]interface{}{
			"key":          ctx.Key,
			"context_type": ctx.ContextType,
			"module":       ctx.Module,
			"is_locked":    ctx.IsLocked,
		}
		if level == 0 || level == 1 {
			item["summary"] = ctx.Summary
		} else {
			item["value"] = s.maskSensitiveInfo(ctx.ValueJSON)
			if level == 4 {
				item["version"] = ctx.Version
				item["updated_at"] = ctx.UpdatedAt
			}
		}
		result = append(result, item)
	}
	return result
}

func (s *ContextDisclosureService) maskSensitiveInfo(content string) string {
	sensitiveKeys := []string{"api_key", "token", "password", "secret", "authorization", "bearer"}
	masked := content
	for _, key := range sensitiveKeys {
		// Case insensitive replacement for JSON keys or similar patterns
		// Simplified version:
		if strings.Contains(strings.ToLower(masked), key) {
			// This is a very basic masker. In a real project, use a proper regex or JSON parser.
			masked = strings.ReplaceAll(masked, key, "[MASKED]")
		}
	}
	return masked
}
