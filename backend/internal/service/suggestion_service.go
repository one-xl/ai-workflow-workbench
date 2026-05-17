package service

import (
	"ai-workflow-workbench/backend/internal/model"
	"strings"

	"gorm.io/gorm"
)

type SuggestNextActionRequest struct {
	SelectedNodeID uint `json:"selected_node_id"`
}

type SuggestionButton struct {
	Label  string `json:"label"`
	Action string `json:"action"`
	Target string `json:"target,omitempty"`
}

type WorkflowSuggestion struct {
	SuggestedAction  string             `json:"suggested_action"`
	Title            string             `json:"title"`
	Reason           string             `json:"reason"`
	PrimaryButton    SuggestionButton   `json:"primary_button"`
	SecondaryButtons []SuggestionButton `json:"secondary_buttons"`
	Warnings         []string           `json:"warnings"`
}

type SuggestionService struct {
	DB *gorm.DB
}

func NewSuggestionService(db *gorm.DB) *SuggestionService {
	return &SuggestionService{DB: db}
}

func (s *SuggestionService) SuggestNextAction(userID, workflowID, selectedNodeID uint) (WorkflowSuggestion, error) {
	var workflow model.Workflow
	if err := s.DB.Where("id = ? AND user_id = ?", workflowID, userID).First(&workflow).Error; err != nil {
		return WorkflowSuggestion{}, err
	}

	var nodes []model.WorkflowNode
	s.DB.Where("workflow_id = ?", workflowID).Order("order_index asc").Find(&nodes)

	var selected *model.WorkflowNode
	for i := range nodes {
		if nodes[i].ID == selectedNodeID {
			selected = &nodes[i]
			break
		}
	}

	var pendingRequests int64
	s.DB.Model(&model.ContextRequest{}).Where("workflow_id = ? AND status = ?", workflowID, "pending").Count(&pendingRequests)
	if pendingRequests > 0 {
		return WorkflowSuggestion{
			SuggestedAction: "approve_context_request",
			Title:           "存在待审批的上下文请求",
			Reason:          "部分节点请求更多上下文，批准或拒绝后总控 Agent 才能继续做更稳的决策。",
			PrimaryButton:   SuggestionButton{Label: "查看上下文请求", Action: "open_context_requests_panel"},
			SecondaryButtons: []SuggestionButton{
				{Label: "查看上下文记忆", Action: "open_context_panel"},
			},
			Warnings: []string{"未处理的 ContextRequest 可能导致节点上下文不足。"},
		}, nil
	}

	for _, node := range nodes {
		if node.Status == "failed" {
			var lastLog model.ExecutionLog
			s.DB.Where("workflow_id = ? AND node_id = ?", workflowID, node.ID).Order("created_at desc").First(&lastLog)

			warnings := []string{"失败节点可能来自模型不可用、API Key 错误、上下文不足或契约冲突。"}
			secondary := []SuggestionButton{
				{Label: "重试失败节点", Action: "retry_failed_node"},
				{Label: "打开模型马桶塞", Action: "open_model_plunger"},
			}

			errCat := categorizeError(lastLog.ErrorMessage)
			switch errCat.Code {
			case "auth_failed":
				warnings = []string{"认证失败：请检查 API Key 是否正确或过期。"}
				secondary = []SuggestionButton{
					{Label: "管理模型平台", Action: "open_model_plunger"},
					{Label: "重试", Action: "retry_failed_node"},
				}
			case "rate_limited":
				warnings = []string{"频率超限：请稍后重试或切换平台。"}
				secondary = []SuggestionButton{
					{Label: "稍后重试", Action: "retry_failed_node"},
					{Label: "切换平台", Action: "open_model_plunger"},
				}
			case "timeout":
				warnings = []string{"调用超时：请检查网络或增加超时时间。"}
				secondary = []SuggestionButton{
					{Label: "重试", Action: "retry_failed_node"},
					{Label: "跳过节点", Action: "skip_node"},
				}
			case "quota_exceeded":
				warnings = []string{"额度不足：请充值或切换平台。"}
				secondary = []SuggestionButton{
					{Label: "切换平台", Action: "open_model_plunger"},
					{Label: "跳过节点", Action: "skip_node"},
				}
			}

			return WorkflowSuggestion{
				SuggestedAction:  "fix_failed_node",
				Title:            "建议先处理失败节点：" + node.Title,
				Reason:           errCat.UserMessage + " " + errCat.RecoveryHint,
				PrimaryButton:    SuggestionButton{Label: "查看失败原因", Action: "open_logs_panel"},
				SecondaryButtons: secondary,
				Warnings:         warnings,
			}, nil
		}
	}

	if selected != nil {
		if selected.Status == "pending" {
			return WorkflowSuggestion{
				SuggestedAction: "run_selected_node",
				Title:           "建议运行当前选中节点",
				Reason:          "当前节点仍处于 pending 状态，可以先单独运行验证输出质量。",
				PrimaryButton:   SuggestionButton{Label: "运行当前节点", Action: "run_selected_node"},
				SecondaryButtons: []SuggestionButton{
					{Label: "查看上下文", Action: "open_context_panel"},
					{Label: "编辑 Prompt", Action: "open_node_panel"},
				},
			}, nil
		}
		if selected.ContractCheckStatus == "failed" || selected.ContractCheckStatus == "warning" {
			return WorkflowSuggestion{
				SuggestedAction: "run_contract_check",
				Title:           "建议处理契约检查结果",
				Reason:          "当前节点存在契约警告或失败，请查看 expected / actual 差异后再继续下游节点。",
				PrimaryButton:   SuggestionButton{Label: "查看契约", Action: "open_contract_panel"},
				SecondaryButtons: []SuggestionButton{
					{Label: "重新检查", Action: "run_contract_check"},
					{Label: "修复输出", Action: "open_node_panel"},
				},
			}, nil
		}
	}

	var unlockedAPIContracts int64
	s.DB.Model(&model.ProjectContext{}).
		Where("workflow_id = ? AND is_locked = ? AND (context_type LIKE ? OR key LIKE ?)", workflowID, false, "%api%", "%api%").
		Count(&unlockedAPIContracts)
	if unlockedAPIContracts > 0 {
		return WorkflowSuggestion{
			SuggestedAction: "lock_api_contract",
			Title:           "建议先锁定 API 契约",
			Reason:          "当前 API 契约已生成但未锁定，后续后端 Handler 和前端 API Client 依赖该契约。",
			PrimaryButton:   SuggestionButton{Label: "查看契约", Action: "open_contract_panel"},
			SecondaryButtons: []SuggestionButton{
				{Label: "运行契约检查", Action: "run_contract_check"},
				{Label: "查看上下文", Action: "open_context_panel"},
			},
			Warnings: []string{"后续代码生成节点依赖已锁定契约。"},
		}, nil
	}

	var schemaContexts int64
	s.DB.Model(&model.ProjectContext{}).
		Where("workflow_id = ? AND (context_type LIKE ? OR key LIKE ?)", workflowID, "%database%", "%schema%").
		Count(&schemaContexts)
	if schemaContexts == 0 && hasNodeType(nodes, "database") {
		return WorkflowSuggestion{
			SuggestedAction: "generate_database_schema",
			Title:           "建议补充数据库结构",
			Reason:          "工作流包含数据库相关节点，但尚未沉淀数据库结构上下文。",
			PrimaryButton:   SuggestionButton{Label: "查看上下文", Action: "open_context_panel"},
			SecondaryButtons: []SuggestionButton{
				{Label: "运行数据库节点", Action: "run_first_pending_node"},
			},
		}, nil
	}

	for _, node := range nodes {
		if node.Status == "pending" {
			return WorkflowSuggestion{
				SuggestedAction: "run_first_pending_node",
				Title:           "建议运行第一个待处理节点",
				Reason:          "工作流还有 pending 节点。可以交给总控 Agent，也可以选择节点单独执行。",
				PrimaryButton:   SuggestionButton{Label: "总控运行", Action: "run_workflow"},
				SecondaryButtons: []SuggestionButton{
					{Label: "查看节点详情", Action: "open_node_panel"},
				},
			}, nil
		}
	}

	if len(nodes) > 0 && allNodesCompleted(nodes) {
		return WorkflowSuggestion{
			SuggestedAction: "export_result",
			Title:           "工作流已完成，可以导出结果",
			Reason:          "所有节点均已完成，建议导出 Markdown 或 JSON，并可运行最终一致性检查。",
			PrimaryButton:   SuggestionButton{Label: "导出 Markdown", Action: "export_markdown"},
			SecondaryButtons: []SuggestionButton{
				{Label: "导出 JSON", Action: "export_json"},
				{Label: "运行最终检查", Action: "run_contract_check"},
			},
		}, nil
	}

	return WorkflowSuggestion{
		SuggestedAction: "no_action_needed",
		Title:           "当前工作流暂无阻塞，可继续执行",
		Reason:          "可以继续运行总控 Agent，或选择一个节点查看详情后单独处理。",
		PrimaryButton:   SuggestionButton{Label: "总控运行", Action: "run_workflow"},
		SecondaryButtons: []SuggestionButton{
			{Label: "查看上下文", Action: "open_context_panel"},
			{Label: "查看日志", Action: "open_logs_panel"},
		},
	}, nil
}

func hasNodeType(nodes []model.WorkflowNode, keyword string) bool {
	for _, node := range nodes {
		if strings.Contains(strings.ToLower(node.NodeType), keyword) {
			return true
		}
	}
	return false
}

func allNodesCompleted(nodes []model.WorkflowNode) bool {
	for _, node := range nodes {
		if node.Status != "completed" && node.Status != "skipped" {
			return false
		}
	}
	return true
}
