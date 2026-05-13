package service

import (
	"ai-workflow-workbench/backend/internal/llm"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/pkg/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"time"
)

type OrchestratorService struct {
	DB     *gorm.DB
	LLM    *llm.Client
	Parent *Service // To access common methods like providerWithKey, saveLog, etc.
}

func NewOrchestratorService(db *gorm.DB, llmClient *llm.Client, parent *Service) *OrchestratorService {
	return &OrchestratorService{DB: db, LLM: llmClient, Parent: parent}
}

const OrchestratorPrompt = `你是 AI Workflow Workbench 的工作流总控智能体。

你不是项目的长期记忆体。
项目事实来自外置 Project Context Memory。
你每次只能看到系统披露给你的上下文。
你必须遵守渐进式披露规则，不能要求一次性读取全部记忆。

你的职责：
1. 根据当前披露的上下文判断节点是否可以执行；
2. 如果上下文不足，明确请求更高层级或更具体的上下文；
3. 只请求当前节点真正需要的上下文；
4. 不得请求与当前节点无关的上下文；
5. 不得绕过 locked_contracts；
6. 不得凭空补全 API、字段、数据库结构；
7. 不得擅自修改已锁定契约；
8. 所有决策必须输出严格 JSON。

上下文披露层级：
- Level 0：最小上下文，只包含当前节点、直接依赖摘要、基础规则；
- Level 1：契约摘要，只包含相关 API、数据库、命名规则摘要；
- Level 2：聚焦契约详情，只包含指定 API、指定表、指定实体的完整信息；
- Level 3：依赖节点详情，只包含指定前置节点的完整输出；
- Level 4：全量审计上下文，只能用于 contract_check 或用户审计。

你必须遵守：
1. 普通节点不得请求 Level 4；
2. 代码生成节点如需生成 handler、service、frontend api client，可以请求 Level 2；
3. 如果当前节点只需要摘要，不要请求完整详情；
4. 如果需要详细 API 契约，必须指定 target_key；
5. 如果需要依赖节点详情，必须指定 dependency node_id；
6. 如果上下文不足，返回 need_more_context；
7. 如果可以执行，返回 run_node；
8. 如果发现契约冲突，返回 contract_conflict；
9. 如果缺少 API 契约或数据库结构，不能凭空生成，必须请求更多上下文或停止；
10. 输出必须是严格 JSON，不要输出 Markdown。

输出格式：
{
  "decision_type": "run_node",
  "required_context": ["level_0_minimal_context", "api_contract_summary"],
  "execution_strategy": "generate_go_handler",
  "risks": ["需要遵守已锁定 API 契约"],
  "next_action": "execute_node",
  "reason": "当前上下文足够执行"
}

如果需要更多上下文：
{
  "decision_type": "need_more_context",
  "context_requests": [
    {
      "request_type": "need_api_contract",
      "target_level": 2,
      "target_module": "workflow",
      "target_key": "POST /api/workflows/analyze",
      "reason": "当前节点要生成 handler，需要完整 API 契约"
    }
  ],
  "reason": "Level 0 上下文不足"
}`

func (s *OrchestratorService) PlanNextAction(ctx context.Context, userID uint, workflowID uint) (model.OrchestratorDecision, error) {
	return model.OrchestratorDecision{}, errors.New("not implemented")
}

func (s *OrchestratorService) BuildDecisionForNode(ctx context.Context, userID uint, workflowID, nodeID uint, extraContext map[string]interface{}) (model.OrchestratorDecision, error) {
	var workflow model.Workflow
	if err := s.DB.First(&workflow, workflowID).Error; err != nil {
		return model.OrchestratorDecision{}, err
	}

	var pack map[string]interface{}
	var err error
	if extraContext == nil {
		pack, err = s.Parent.ContextDisclosure.BuildMinimalContextPack(workflowID, nodeID)
	} else {
		pack = extraContext
	}

	if err != nil {
		return model.OrchestratorDecision{}, err
	}

	packJSON, _ := json.MarshalIndent(pack, "", "  ")

	provider, apiKey, err := s.Parent.providerWithKey(userID, *workflow.ModelProviderID)
	if err != nil {
		return model.OrchestratorDecision{}, err
	}

	start := time.Now()
	content, usage, _, responseRaw, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: OrchestratorPrompt},
		{Role: "user", Content: fmt.Sprintf("Current Context Pack:\n%s", string(packJSON))},
	})

	if err != nil {
		return model.OrchestratorDecision{}, err
	}

	var decisionData struct {
		DecisionType            string                 `json:"decision_type"`
		RequiredContext         []string               `json:"required_context"`
		SelectedModelProviderID uint                   `json:"selected_model_provider_id"`
		ExecutionStrategy       string                 `json:"execution_strategy"`
		Risks                   []string               `json:"risks"`
		NextAction              string                 `json:"next_action"`
		Reason                  string                 `json:"reason"`
		ContextRequests         []model.ContextRequest `json:"context_requests"`
	}

	if err := json.Unmarshal([]byte(utils.StripJSONFence(content)), &decisionData); err != nil {
		return model.OrchestratorDecision{}, fmt.Errorf("failed to parse orchestrator decision: %v", err)
	}

	reqCtxJSON, _ := json.Marshal(decisionData.RequiredContext)
	risksJSON, _ := json.Marshal(decisionData.Risks)

	decision := model.OrchestratorDecision{
		WorkflowID:              workflowID,
		NodeID:                  &nodeID,
		DecisionType:            decisionData.DecisionType,
		RequiredContextJSON:     string(reqCtxJSON),
		SelectedModelProviderID: &decisionData.SelectedModelProviderID,
		ExecutionStrategy:       decisionData.ExecutionStrategy,
		RisksJSON:               string(risksJSON),
		NextAction:              decisionData.NextAction,
		Reason:                  decisionData.Reason,
		RawResponse:             content,
	}

	if err := s.DB.Create(&decision).Error; err != nil {
		return decision, err
	}

	// If decision needs more context, we'll handle it in RunNodeWithOrchestrator
	if decision.DecisionType == "need_more_context" {
		for _, req := range decisionData.ContextRequests {
			req.WorkflowID = workflowID
			req.NodeID = nodeID
			s.DB.Create(&req)
		}
	}

	s.Parent.saveLog(workflowID, &nodeID, &provider.ID, "orchestrator_decision", []byte("Context Pack sent to Orchestrator"), responseRaw, "", usage.TotalTokens, start)

	return decision, nil
}

func (s *OrchestratorService) RunNodeWithOrchestrator(ctx context.Context, userID uint, workflowID, nodeID uint) (model.WorkflowNode, error) {
	var currentPack map[string]interface{}
	var lastDecision model.OrchestratorDecision
	var err error

	// Multi-round disclosure (max 3 rounds)
	for round := 1; round <= 3; round++ {
		s.DB.Model(&model.AgentState{}).Where("workflow_id = ?", workflowID).Updates(map[string]interface{}{
			"status": "planning",
			"state_json": fmt.Sprintf(`{"rounds": %d, "current_node_id": %d}`, round, nodeID),
		})

		decision, err := s.BuildDecisionForNode(ctx, userID, workflowID, nodeID, currentPack)
		if err != nil {
			return model.WorkflowNode{}, err
		}
		lastDecision = decision

		if decision.DecisionType != "need_more_context" {
			break
		}

		// Process context requests
		var requests []model.ContextRequest
		s.DB.Where("workflow_id = ? AND node_id = ? AND status = ?", workflowID, nodeID, "pending").Find(&requests)
		
		newContextItems := make(map[string]interface{})
		for _, req := range requests {
			pack, err := s.Parent.ContextDisclosure.RequestMoreContext(workflowID, nodeID, req)
			if err == nil {
				for k, v := range pack {
					newContextItems[k] = v
				}
				s.DB.Model(&req).Update("status", "fulfilled")
			} else {
				s.DB.Model(&req).Update("status", "rejected")
			}
		}

		if len(newContextItems) == 0 {
			break // No more context could be fulfilled
		}

		// Merge new context into current pack
		if currentPack == nil {
			currentPack, _ = s.Parent.ContextDisclosure.BuildMinimalContextPack(workflowID, nodeID)
		}
		for k, v := range newContextItems {
			currentPack[k] = v
		}
		currentPack["round"] = round + 1
	}

	var node model.WorkflowNode
	s.DB.First(&node, nodeID)

	if lastDecision.DecisionType != "run_node" {
		node.Status = "failed"
		s.DB.Model(&node).Update("status", "failed")
		return node, fmt.Errorf("orchestrator blocked execution: %s (Reason: %s)", lastDecision.DecisionType, lastDecision.Reason)
	}

	// Use final currentPack for node execution
	if currentPack == nil {
		currentPack, _ = s.Parent.ContextDisclosure.BuildMinimalContextPack(workflowID, nodeID)
	}
	packJSON, _ := json.MarshalIndent(currentPack, "", "  ")

	var workflow model.Workflow
	s.DB.First(&workflow, workflowID)
	
	provider, apiKey, err := s.Parent.providerWithKey(userID, *workflow.ModelProviderID)
	if err != nil {
		return node, err
	}

	start := time.Now()
	s.DB.Model(&node).Update("status", "running")
	s.Parent.publishNode(workflowID, node.ID, "node")

	runNodePrompt := `你正在执行 AI Workflow Workbench 的一个工作流节点。
你只能使用 context_pack 中已经披露的信息。
你不能假设未披露的 API、数据库字段、前端字段、状态码或文件结构。
如果缺少必要信息，请返回 need_more_context，而不是凭空生成。
你必须严格遵守 locked_contracts 和 forbidden_changes。
你不得请求无关上下文。`

	userPrompt := fmt.Sprintf("Context Pack:\n%s\n\nTask:\n%s\n\nPrompt:\n%s\n\nInput:\n%s", string(packJSON), node.Description, node.Prompt, node.Input)

	content, usage, _, responseRaw, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: runNodePrompt},
		{Role: "user", Content: userPrompt},
	})

	status := "completed"
	errText := ""
	if err != nil {
		status = "failed"
		errText = err.Error()
	}

	s.DB.Model(&node).Updates(map[string]interface{}{"status": status, "output": content})

	// Summarize and validate
	summary, _ := s.Parent.Context.SummarizeNodeOutput(workflowID, nodeID, content)
	s.DB.Model(&node).Update("output_summary", summary)
	
	valResult, _ := s.Parent.Context.ValidateAgainstLockedContracts(workflowID, nodeID, content)
	valJSON, _ := json.Marshal(valResult)
	checkStatus := "pass"
	if passed, ok := valResult["passed"].(bool); !passed || !ok {
		checkStatus = "failed"
	}
	s.DB.Model(&node).Updates(map[string]interface{}{
		"contract_check_status":     checkStatus,
		"contract_check_result_json": string(valJSON),
	})

	s.Parent.saveLog(workflowID, &node.ID, &provider.ID, status, []byte(userPrompt), responseRaw, errText, usage.TotalTokens, start)
	s.Parent.publishNode(workflowID, node.ID, "node")
	s.Parent.refreshProgress(workflowID)
	s.DB.Model(&model.AgentState{}).Where("workflow_id = ?", workflowID).Update("status", "idle")

	return node, nil
}
