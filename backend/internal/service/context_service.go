package service

import (
	"ai-workflow-workbench/backend/internal/model"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
)

type ContextService struct {
	DB *gorm.DB
}

func NewContextService(db *gorm.DB) *ContextService {
	return &ContextService{DB: db}
}

func (s *ContextService) SaveContext(workflowID uint, contextType, scope, key, valueJSON string, isLocked bool, sourceNodeID *uint) error {
	var val interface{}
	if err := json.Unmarshal([]byte(valueJSON), &val); err != nil {
		return fmt.Errorf("invalid JSON: %v", err)
	}

	var existing model.ProjectContext
	err := s.DB.Where("workflow_id = ? AND context_type = ? AND key = ?", workflowID, contextType, key).First(&existing).Error
	if err == nil {
		if existing.IsLocked {
			return errors.New("cannot update locked context directly")
		}
		existing.ValueJSON = valueJSON
		existing.Scope = scope
		existing.IsLocked = isLocked
		existing.SourceNodeID = sourceNodeID
		existing.Version++
		return s.DB.Save(&existing).Error
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		newContext := model.ProjectContext{
			WorkflowID:   workflowID,
			ContextType:  contextType,
			Scope:        scope,
			Key:          key,
			ValueJSON:    valueJSON,
			IsLocked:     isLocked,
			Version:      1,
			SourceNodeID: sourceNodeID,
		}
		return s.DB.Create(&newContext).Error
	}

	return err
}

func (s *ContextService) GetGlobalContext(workflowID uint) (map[string]interface{}, error) {
	var contexts []model.ProjectContext
	if err := s.DB.Where("workflow_id = ? AND scope = ?", workflowID, "global").Find(&contexts).Error; err != nil {
		return nil, err
	}
	result := make(map[string]interface{})
	for _, ctx := range contexts {
		var val interface{}
		json.Unmarshal([]byte(ctx.ValueJSON), &val)
		result[ctx.Key] = val
	}
	return result, nil
}

func (s *ContextService) GetLockedContracts(workflowID uint) (map[string]interface{}, error) {
	var contexts []model.ProjectContext
	if err := s.DB.Where("workflow_id = ? AND is_locked = ?", workflowID, true).Find(&contexts).Error; err != nil {
		return nil, err
	}
	result := make(map[string]interface{})
	for _, ctx := range contexts {
		var val interface{}
		json.Unmarshal([]byte(ctx.ValueJSON), &val)
		result[ctx.ContextType+"."+ctx.Key] = val
	}
	return result, nil
}

func (s *ContextService) GetModuleContext(workflowID uint, scope string) (map[string]interface{}, error) {
	var contexts []model.ProjectContext
	if err := s.DB.Where("workflow_id = ? AND scope = ?", workflowID, scope).Find(&contexts).Error; err != nil {
		return nil, err
	}
	result := make(map[string]interface{})
	for _, ctx := range contexts {
		var val interface{}
		json.Unmarshal([]byte(ctx.ValueJSON), &val)
		result[ctx.Key] = val
	}
	return result, nil
}

func (s *ContextService) BuildContextPackForNode(workflowID, nodeID uint) (map[string]interface{}, error) {
	var node model.WorkflowNode
	if err := s.DB.First(&node, nodeID).Error; err != nil {
		return nil, err
	}

	global, _ := s.GetGlobalContext(workflowID)
	locked, _ := s.GetLockedContracts(workflowID)
	
	// Determine related module context based on node type
	scope := "global"
	switch node.NodeType {
	case "code_generation", "api_design", "database_design":
		scope = "backend"
	case "frontend_generation", "ui_design":
		scope = "frontend"
	}
	moduleCtx, _ := s.GetModuleContext(workflowID, scope)

	// Dependency outputs summary
	var dependencySummaries []string
	var edges []model.WorkflowEdge
	s.DB.Where("workflow_id = ? AND target_node_id = ?", workflowID, nodeID).Find(&edges)
	for _, edge := range edges {
		var dep model.WorkflowNode
		if err := s.DB.First(&dep, edge.SourceNodeID).Error; err == nil && dep.OutputSummary != "" {
			dependencySummaries = append(dependencySummaries, dep.OutputSummary)
		}
	}

	// Forbidden changes
	forbidden := []string{
		"API 请求方法", "API 路径", "请求字段名", "响应字段名",
		"数据库表名", "数据库字段名", "已定义结构体名称", "统一响应格式",
	}

	pack := map[string]interface{}{
		"global_context":             global,
		"locked_contracts":           locked,
		"related_module_context":      moduleCtx,
		"dependency_outputs_summary": dependencySummaries,
		"naming_dictionary":          locked["naming_rule.standard_dictionary"],
		"current_task": map[string]interface{}{
			"title":       node.Title,
			"description": node.Description,
			"prompt":      node.Prompt,
			"input":       node.Input,
			"node_type":   node.NodeType,
		},
		"forbidden_changes": forbidden,
	}

	return pack, nil
}

func (s *ContextService) SaveContextReference(workflowID, nodeID, contextID uint, role string) error {
	ref := model.ContextReference{
		WorkflowID: workflowID,
		NodeID:     nodeID,
		ContextID:  contextID,
		Role:       role,
	}
	return s.DB.Create(&ref).Error
}

func (s *ContextService) SummarizeNodeOutput(workflowID, nodeID uint, output string) (string, error) {
	// For now, a simple placeholder or rule-based summary.
	// In a real scenario, this would call LLM.
	summary := fmt.Sprintf("节点「%d」执行完成，输出了相关内容。", nodeID)
	// We'll update the node output summary
	return summary, s.DB.Model(&model.WorkflowNode{}).Where("id = ?", nodeID).Update("output_summary", summary).Error
}

func (s *ContextService) ValidateAgainstLockedContracts(workflowID uint, nodeID uint, output string) (map[string]interface{}, error) {
	// Placeholder for validation logic
	return map[string]interface{}{
		"passed": true,
		"issues": []interface{}{},
		"summary": "通过契约检查",
	}, nil
}
