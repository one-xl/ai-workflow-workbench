package service

import (
	"ai-workflow-workbench/backend/internal/config"
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/exporter"
	"ai-workflow-workbench/backend/internal/llm"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/realtime"
	"ai-workflow-workbench/backend/internal/repository"
	"ai-workflow-workbench/backend/internal/security"
	wf "ai-workflow-workbench/backend/internal/workflow"
	"ai-workflow-workbench/backend/pkg/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

const (
	maxWorkflowNodes     = 100
	maxDecomposeChildren = 20
	maxNodeLevel         = 3
	maxEstimatedTokens   = 8000
)

type Service struct {
	DB           *gorm.DB
	Config       config.Config
	LLM          *llm.Client
	Events       *realtime.Hub
	Context           *ContextService
	Contract          *ContractService
	Orchestrator      *OrchestratorService
	ContextDisclosure *ContextDisclosureService
	runMu             sync.Mutex
	runCancels   map[uint]context.CancelFunc
}

func New(db *gorm.DB, cfg config.Config) *Service {
	s := &Service{
		DB: db, Config: cfg, LLM: llm.New(cfg.LLMTimeoutSeconds),
		Events: realtime.NewHub(), runCancels: map[uint]context.CancelFunc{},
	}
	s.Context = NewContextService(db)
	s.Contract = NewContractService(db)
	s.ContextDisclosure = NewContextDisclosureService(db)
	s.Orchestrator = NewOrchestratorService(db, s.LLM, s)
	return s
}

func (s *Service) AnalyzeWorkflow(ctx context.Context, userID uint, req dto.AnalyzeWorkflowRequest) (dto.WorkflowDetail, error) {
	if hits := security.DetectPromptInjection(req.OriginalRequirement); len(hits) > 0 {
		return dto.WorkflowDetail{}, fmt.Errorf("需求中包含高风险指令：%s。请删除相关内容后重试", strings.Join(hits, "、"))
	}

	provider, apiKey, err := s.providerWithKey(userID, req.ModelProviderID)
	if err != nil {
		return dto.WorkflowDetail{}, err
	}
	start := time.Now()
	content, usage, requestRaw, responseRaw, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: repository.AnalyzePrompt},
		{Role: "user", Content: req.OriginalRequirement},
	})
	if err != nil {
		s.saveLog(0, nil, &provider.ID, "failed", requestRaw, responseRaw, err.Error(), usage.TotalTokens, start)
		return dto.WorkflowDetail{}, friendlyAIError(err)
	}

	plan, err := parseAndValidatePlan(content)
	if err != nil {
		s.saveLog(0, nil, &provider.ID, "failed", requestRaw, []byte(content), err.Error(), usage.TotalTokens, start)
		return dto.WorkflowDetail{}, err
	}

	var detail dto.WorkflowDetail
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		workflow := model.Workflow{
			UserID: userID, Title: plan.Workflow.Title, Description: plan.Workflow.Description,
			OriginalRequirement: req.OriginalRequirement, Status: "pending", Progress: 0, ModelProviderID: &provider.ID,
		}
		if err := tx.Create(&workflow).Error; err != nil {
			return err
		}

		tempMap := map[string]uint{}
		nodes := make([]model.WorkflowNode, 0, len(plan.Nodes))
		for i, n := range plan.Nodes {
			var parentID *uint
			if n.ParentTempID != nil {
				if id, ok := tempMap[*n.ParentTempID]; ok {
					parentID = &id
				}
			}
			node := model.WorkflowNode{
				WorkflowID: workflow.ID, ParentNodeID: parentID, Title: n.Title, Description: n.Description,
				NodeType: n.NodeType, Level: defaultInt(n.Level, 1), Status: "pending", Prompt: n.Prompt, Input: n.Input,
				XPosition: float64((i % 4) * 300), YPosition: float64((i / 4) * 180), OrderIndex: defaultInt(n.OrderIndex, i+1),
				EstimatedTokens: boundedTokens(n.EstimatedTokens), MaxOnceSolvable: n.MaxOnceSolvable,
			}
			if err := tx.Create(&node).Error; err != nil {
				return err
			}
			tempMap[n.TempID] = node.ID
			nodes = append(nodes, node)
		}

		edges := make([]model.WorkflowEdge, 0, len(plan.Edges))
		for _, e := range plan.Edges {
			source, sourceOK := tempMap[e.SourceTempID]
			target, targetOK := tempMap[e.TargetTempID]
			if sourceOK && targetOK && source != target {
				edges = append(edges, model.WorkflowEdge{
					WorkflowID: workflow.ID, SourceNodeID: source, TargetNodeID: target,
					EdgeType: defaultString(e.EdgeType, "dependency"),
				})
			}
		}
		if err := wf.ValidateDAG(nodes, edges); err != nil {
			return err
		}
		if len(edges) > 0 {
			if err := tx.Create(&edges).Error; err != nil {
				return err
			}
		}
		detail = dto.WorkflowDetail{Workflow: workflow, Nodes: nodes, Edges: edges}
		return nil
	})
	if err != nil {
		s.saveLog(detail.Workflow.ID, nil, &provider.ID, "failed", requestRaw, responseRaw, err.Error(), usage.TotalTokens, start)
		return dto.WorkflowDetail{}, err
	}
	s.saveLog(detail.Workflow.ID, nil, &provider.ID, "completed", requestRaw, responseRaw, "", usage.TotalTokens, start)
	
	// Initialize default contexts
	s.InitDefaultContexts(detail.Workflow.ID)
	
	return detail, nil
}

func (s *Service) InitDefaultContexts(workflowID uint) {
	techStack := map[string]interface{}{
		"backend_language": "Go",
		"backend_framework": "Gin",
		"frontend_framework": "Vue 3",
		"database": "SQLite",
		"orm": "GORM",
		"api_style": "RESTful",
	}
	v, _ := json.Marshal(techStack)
	s.Context.SaveContext(workflowID, "global", "global", "tech_stack", string(v), true, nil)

	responseFormat := map[string]interface{}{
		"success": map[string]interface{}{"code": 0, "message": "success", "data": map[string]interface{}{}},
		"error": map[string]interface{}{"code": "non_zero", "message": "error message", "data": nil},
	}
	v, _ = json.Marshal(responseFormat)
	s.Context.SaveContext(workflowID, "global", "global", "unified_response", string(v), true, nil)

	namingRule := map[string]interface{}{
		"database": "snake_case",
		"json": "snake_case",
		"go_struct": "PascalCase",
		"frontend_variable": "camelCase",
		"api_path": "kebab-case or plural resource style",
	}
	v, _ = json.Marshal(namingRule)
	s.Context.SaveContext(workflowID, "naming_rule", "global", "naming_conventions", string(v), true, nil)
	
	// ... add more as per requirement
}

func (s *Service) RunNode(ctx context.Context, userID uint, workflowID, nodeID uint) (model.WorkflowNode, error) {
	var workflow model.Workflow
	var node model.WorkflowNode
	if err := s.DB.Where("user_id = ?", userID).First(&workflow, workflowID).Error; err != nil {
		return node, err
	}
	if err := s.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		return node, err
	}

	if node.Status == "skipped" {
		return node, errors.New("节点已跳过，如需执行请先编辑状态")
	}

	if workflow.ModelProviderID == nil {
		return node, errors.New("工作流未绑定模型平台")
	}
	if err := s.ensureDependenciesCompleted(workflowID, node.ID); err != nil {
		return node, err
	}

	provider, apiKey, err := s.providerWithKey(userID, *workflow.ModelProviderID)
	if err != nil {
		return node, err
	}
	contextText, refTitles := s.dependencyContext(workflowID, node.ID)
	start := time.Now()
	s.DB.Model(&node).Update("status", "running")
	s.publishNode(workflowID, node.ID, "node")
	s.publishSnapshot(workflowID, "workflow")
	content, usage, _, responseRaw, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: repository.RunNodePrompt},
		{Role: "user", Content: fmt.Sprintf("工作流需求：%s\n依赖上下文：\n%s\n当前节点：%s\n节点描述：%s\nPrompt：%s\n输入：%s", workflow.OriginalRequirement, contextText, node.Title, node.Description, node.Prompt, node.Input)},
	})

	status := "completed"
	errText := ""
	if err != nil {
		status = "failed"
		errText = err.Error()
		if errors.Is(err, context.Canceled) {
			status = "canceled"
			errText = "工作流运行已取消"
		}
	}
	content = annotateDangerousOutput(content)
	s.DB.Model(&node).Updates(map[string]interface{}{"status": status, "output": content})
	
	logMsg := fmt.Sprintf("上下文节点：%s\n\n%s", strings.Join(refTitles, ", "), contextText)
	s.saveLog(workflowID, &node.ID, &provider.ID, status, []byte(logMsg), responseRaw, errText, usage.TotalTokens, start)
	s.publishNode(workflowID, node.ID, "node")
	if err != nil {
		s.refreshProgress(workflowID)
		return node, friendlyAIError(err)
	}
	s.refreshProgress(workflowID)
	s.DB.First(&node, nodeID)
	if node.Status == "completed" && node.Output != "" {
		s.createArtifactFromNode(userID, workflowID, node)
	}
	return node, nil
}

func (s *Service) createArtifactFromNode(userID uint, workflowID uint, node model.WorkflowNode) {
	artifactType := ""
	format := "plain"
	switch node.NodeType {
	case "code_generation":
		artifactType = "code"
		format = "markdown" // Often returned as markdown code blocks
	case "video_script_generation", "video_script":
		artifactType = "script"
		format = "markdown"
	case "image_prompt_generation", "image_prompt":
		artifactType = "image_prompt"
		format = "plain"
	case "test_case_generation":
		artifactType = "test_case"
		format = "markdown"
	case "review_summary", "summary":
		artifactType = "document"
		format = "markdown"
	}

	if artifactType != "" {
		s.DB.Create(&model.Artifact{
			UserID: userID, WorkflowID: workflowID, NodeID: &node.ID,
			Name: node.Title, ArtifactType: artifactType, Content: node.Output, Format: format,
		})
	}
}

func (s *Service) RunWorkflow(ctx context.Context, userID uint, workflowID uint) error {
	runCtx, cancel, err := s.registerRun(ctx, workflowID)
	if err != nil {
		return err
	}
	defer s.unregisterRun(workflowID)
	defer cancel()

	var workflow model.Workflow
	if err := s.DB.Where("user_id = ?", userID).First(&workflow, workflowID).Error; err != nil {
		return err
	}

	var nodes []model.WorkflowNode
	var edges []model.WorkflowEdge
	if err := s.DB.Where("workflow_id = ?", workflowID).Order("order_index asc").Find(&nodes).Error; err != nil {
		return err
	}
	s.DB.Where("workflow_id = ?", workflowID).Find(&edges)
	ordered, err := wf.TopologicalStrict(nodes, edges)
	if err != nil {
		s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "failed")
		s.publishSnapshot(workflowID, "final")
		return err
	}

	s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "running")
	// Reset failed/blocked nodes to pending for this run
	s.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ? AND status IN ?", workflowID, []string{"failed", "blocked"}).Update("status", "pending")
	s.publishSnapshot(workflowID, "workflow")
	for _, node := range ordered {
		if err := runCtx.Err(); err != nil {
			s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "canceled")
			s.publishSnapshot(workflowID, "final")
			return errors.New("工作流运行已取消")
		}
		if node.Status == "completed" || node.Status == "skipped" {
			continue
		}
		if err := s.ensureDependenciesCompleted(workflowID, node.ID); err != nil {
			s.DB.Model(&model.WorkflowNode{}).Where("id = ?", node.ID).Update("status", "blocked")
			s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "failed")
			s.publishSnapshot(workflowID, "final")
			return err
		}
		if _, err := s.RunNode(runCtx, userID, workflowID, node.ID); err != nil {
			if errors.Is(runCtx.Err(), context.Canceled) {
				s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "canceled")
				s.publishSnapshot(workflowID, "final")
				return errors.New("工作流运行已取消")
			}
			s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "failed")
			s.publishSnapshot(workflowID, "final")
			return err
		}
	}
	s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Updates(map[string]interface{}{"status": "completed", "progress": 100})
	s.publishSnapshot(workflowID, "final")
	return nil
}

func (s *Service) SkipNode(userID uint, workflowID, nodeID uint) (model.WorkflowNode, error) {
	var workflow model.Workflow
	if err := s.DB.Where("user_id = ?", userID).First(&workflow, workflowID).Error; err != nil {
		return model.WorkflowNode{}, err
	}
	var node model.WorkflowNode
	if err := s.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		return node, err
	}
	if node.Status == "running" {
		return node, errors.New("运行中的节点不能直接跳过，请先取消工作流")
	}
	output := node.Output
	if output == "" {
		output = "该节点已被用户手动跳过。"
	}
	if err := s.DB.Model(&node).Updates(map[string]interface{}{"status": "skipped", "output": output}).Error; err != nil {
		return node, err
	}
	s.DB.First(&node, nodeID)
	s.saveLog(workflowID, &node.ID, nil, "skipped", nil, nil, "用户手动跳过节点", 0, time.Now())
	s.publishNode(workflowID, node.ID, "node")
	s.refreshProgress(workflowID)
	return node, nil
}

func (s *Service) CancelWorkflow(workflowID uint) bool {
	s.runMu.Lock()
	cancel := s.runCancels[workflowID]
	s.runMu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Update("status", "canceling")
	s.publishSnapshot(workflowID, "workflow")
	return true
}

func (s *Service) DecomposeNode(ctx context.Context, userID uint, workflowID, nodeID uint) ([]model.WorkflowNode, error) {
	var workflow model.Workflow
	var node model.WorkflowNode
	if err := s.DB.Where("user_id = ?", userID).First(&workflow, workflowID).Error; err != nil {
		return nil, err
	}
	if err := s.DB.Where("workflow_id = ?", workflowID).First(&node, nodeID).Error; err != nil {
		return nil, err
	}
	if workflow.ModelProviderID == nil {
		return nil, errors.New("工作流未绑定模型平台")
	}
	if node.MaxOnceSolvable {
		return nil, errors.New("当前节点已标记为一次调用可完成的最小合理单元，不建议继续拆分")
	}
	if node.Level >= maxNodeLevel {
		return nil, fmt.Errorf("节点最大拆分层级为 %d 层", maxNodeLevel)
	}
	var currentCount int64
	s.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ?", workflowID).Count(&currentCount)
	if currentCount >= maxWorkflowNodes {
		return nil, fmt.Errorf("单个工作流最多允许 %d 个节点", maxWorkflowNodes)
	}

	provider, apiKey, err := s.providerWithKey(userID, *workflow.ModelProviderID)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	content, usage, requestRaw, responseRaw, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: repository.DecomposePrompt},
		{Role: "user", Content: fmt.Sprintf("原始需求：%s\n待拆分节点：%s\n描述：%s\nPrompt：%s", workflow.OriginalRequirement, node.Title, node.Description, node.Prompt)},
	})
	if err != nil {
		s.saveLog(workflowID, &node.ID, &provider.ID, "failed", requestRaw, responseRaw, err.Error(), usage.TotalTokens, start)
		return nil, friendlyAIError(err)
	}
	plan, err := parseAndValidateDecomposePlan(content)
	if err != nil {
		s.saveLog(workflowID, &node.ID, &provider.ID, "failed", requestRaw, []byte(content), err.Error(), usage.TotalTokens, start)
		return nil, err
	}
	if len(plan.Nodes) > maxDecomposeChildren {
		return nil, fmt.Errorf("单次拆分最多生成 %d 个子节点", maxDecomposeChildren)
	}
	if int(currentCount)+len(plan.Nodes) > maxWorkflowNodes {
		return nil, fmt.Errorf("拆分后将超过单个工作流 %d 个节点的上限", maxWorkflowNodes)
	}

	var created []model.WorkflowNode
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		for i, n := range plan.Nodes {
			parentID := node.ID
			child := model.WorkflowNode{
				WorkflowID: workflowID, ParentNodeID: &parentID, Title: n.Title, Description: n.Description,
				NodeType: n.NodeType, Level: node.Level + 1, Status: "pending", Prompt: n.Prompt, Input: n.Input,
				XPosition: node.XPosition + 280, YPosition: node.YPosition + float64(i*150),
				OrderIndex: node.OrderIndex*100 + i + 1, EstimatedTokens: boundedTokens(n.EstimatedTokens),
				MaxOnceSolvable: n.MaxOnceSolvable,
			}
			if err := tx.Create(&child).Error; err != nil {
				return err
			}
			created = append(created, child)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.saveLog(workflowID, &node.ID, &provider.ID, "completed", requestRaw, responseRaw, "", usage.TotalTokens, start)
	return created, nil
}

func (s *Service) Export(userID uint, workflowID uint, format string) (string, string, error) {
	var workflow model.Workflow
	var nodes []model.WorkflowNode
	if err := s.DB.Where("user_id = ?", userID).First(&workflow, workflowID).Error; err != nil {
		return "", "", err
	}
	s.DB.Where("workflow_id = ?", workflowID).Order("order_index asc").Find(&nodes)
	if format == "json" {
		body, _ := json.MarshalIndent(map[string]interface{}{"workflow": workflow, "nodes": nodes}, "", "  ")
		return "application/json; charset=utf-8", security.SanitizeText(string(body)), nil
	}
	contentType, content := exporter.Export(workflow, nodes, format)
	return contentType, security.SanitizeText(content), nil
}

func (s *Service) providerWithKey(userID uint, id uint) (model.ModelProvider, string, error) {
	var provider model.ModelProvider
	if err := s.DB.Where("user_id = ?", userID).First(&provider, id).Error; err != nil {
		return provider, "", err
	}
	apiKey, err := security.Decrypt(s.Config.AESSecret, provider.APIKeyEncrypted)
	return provider, apiKey, err
}

func (s *Service) saveLog(workflowID uint, nodeID *uint, providerID *uint, status string, req []byte, resp []byte, errMsg string, usage int, start time.Time) {
	s.DB.Create(&model.ExecutionLog{
		WorkflowID: workflowID, NodeID: nodeID, ModelProviderID: providerID,
		RequestPayload:  security.TruncateForLog(string(req)),
		ResponsePayload: security.TruncateForLog(string(resp)),
		Status:          status, ErrorMessage: security.TruncateForLog(errMsg),
		TokenUsage: usage, DurationMS: time.Since(start).Milliseconds(),
	})
}

func (s *Service) dependencyContext(workflowID, nodeID uint) (string, []string) {
	var edges []model.WorkflowEdge
	s.DB.Where("workflow_id = ? AND target_node_id = ?", workflowID, nodeID).Find(&edges)
	var result string
	var titles []string
	const maxNodeChars = 3000
	const maxTotalChars = 12000

	for _, edge := range edges {
		var n model.WorkflowNode
		if err := s.DB.First(&n, edge.SourceNodeID).Error; err == nil && n.Output != "" {
			titles = append(titles, n.Title)
			output := n.Output
			if len(output) > maxNodeChars {
				output = output[:maxNodeChars] + "\n... (内容已截断)"
			}
			result += "## " + n.Title + "\n" + output + "\n"
		}
	}

	if len(result) > maxTotalChars {
		result = result[:maxTotalChars] + "\n... (总上下文已达上限，后续内容已忽略)"
	}
	return result, titles
}

func (s *Service) ensureDependenciesCompleted(workflowID, nodeID uint) error {
	var edges []model.WorkflowEdge
	s.DB.Where("workflow_id = ? AND target_node_id = ?", workflowID, nodeID).Find(&edges)
	for _, edge := range edges {
		var dep model.WorkflowNode
		if err := s.DB.First(&dep, edge.SourceNodeID).Error; err != nil {
			return err
		}
		if dep.Status != "completed" && dep.Status != "skipped" {
			return fmt.Errorf("依赖节点「%s」尚未完成，当前节点暂不能执行", dep.Title)
		}
	}
	return nil
}

func (s *Service) refreshProgress(workflowID uint) {
	var total, done int64
	s.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ? AND status <> ?", workflowID, "skipped").Count(&total)
	s.DB.Model(&model.WorkflowNode{}).Where("workflow_id = ? AND status = ?", workflowID, "completed").Count(&done)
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
	s.DB.Model(&model.Workflow{}).Where("id = ?", workflowID).Updates(map[string]interface{}{"progress": progress, "status": status})
	s.publishSnapshot(workflowID, "workflow")
}

func (s *Service) SubscribeWorkflow(workflowID uint) chan realtime.Event {
	return s.Events.Subscribe(workflowID)
}

func (s *Service) UnsubscribeWorkflow(workflowID uint, ch chan realtime.Event) {
	s.Events.Unsubscribe(workflowID, ch)
}

func (s *Service) registerRun(ctx context.Context, workflowID uint) (context.Context, context.CancelFunc, error) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if _, exists := s.runCancels[workflowID]; exists {
		return nil, nil, errors.New("工作流正在运行中")
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.runCancels[workflowID] = cancel
	return runCtx, cancel, nil
}

func (s *Service) unregisterRun(workflowID uint) {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	delete(s.runCancels, workflowID)
}

func (s *Service) ProgressSnapshot(workflowID uint) (dto.WorkflowProgressEvent, error) {
	var workflow model.Workflow
	var nodes []model.WorkflowNode
	if err := s.DB.First(&workflow, workflowID).Error; err != nil {
		return dto.WorkflowProgressEvent{}, err
	}
	if err := s.DB.Where("workflow_id = ?", workflowID).Order("order_index asc").Find(&nodes).Error; err != nil {
		return dto.WorkflowProgressEvent{}, err
	}
	return dto.WorkflowProgressEvent{Workflow: workflow, Nodes: nodes}, nil
}

func (s *Service) publishSnapshot(workflowID uint, eventType string) {
	snapshot, err := s.ProgressSnapshot(workflowID)
	if err != nil {
		return
	}
	s.Events.Publish(workflowID, realtime.Event{Type: eventType, Data: snapshot})
}

func (s *Service) publishNode(workflowID, nodeID uint, eventType string) {
	var node model.WorkflowNode
	if err := s.DB.First(&node, nodeID).Error; err != nil {
		return
	}
	s.Events.Publish(workflowID, realtime.Event{Type: eventType, Data: node})
}

func parseAndValidatePlan(content string) (dto.AIWorkflowPlan, error) {
	var plan dto.AIWorkflowPlan
	if err := json.Unmarshal([]byte(utils.StripJSONFence(content)), &plan); err != nil {
		return plan, errors.New("AI 返回内容不是合法 JSON，请调整模型或重试")
	}
	return plan, validatePlan(plan)
}

func parseAndValidateDecomposePlan(content string) (dto.AIWorkflowPlan, error) {
	var plan dto.AIWorkflowPlan
	if err := json.Unmarshal([]byte(utils.StripJSONFence(content)), &plan); err != nil {
		return plan, errors.New("AI 返回内容不是合法 JSON，请调整模型或重试")
	}
	if len(plan.Nodes) == 0 {
		return plan, errors.New("AI JSON 缺少 nodes")
	}
	if len(plan.Nodes) > maxDecomposeChildren {
		return plan, fmt.Errorf("单次拆分最多生成 %d 个子节点", maxDecomposeChildren)
	}
	seen := map[string]bool{}
	for _, n := range plan.Nodes {
		if strings.TrimSpace(n.TempID) == "" || strings.TrimSpace(n.Title) == "" || strings.TrimSpace(n.NodeType) == "" || strings.TrimSpace(n.Prompt) == "" {
			return plan, errors.New("AI JSON 节点缺少 temp_id/title/node_type/prompt")
		}
		if seen[n.TempID] {
			return plan, fmt.Errorf("AI JSON 存在重复节点 temp_id：%s", n.TempID)
		}
		seen[n.TempID] = true
		if n.EstimatedTokens > maxEstimatedTokens {
			return plan, fmt.Errorf("AI JSON 节点 %s 的 estimated_tokens 超过上限 %d", n.Title, maxEstimatedTokens)
		}
	}
	return plan, nil
}

func validatePlan(plan dto.AIWorkflowPlan) error {
	if strings.TrimSpace(plan.Workflow.Title) == "" {
		return errors.New("AI JSON 缺少 workflow.title")
	}
	if len(plan.Nodes) == 0 {
		return errors.New("AI JSON 缺少 nodes")
	}
	if len(plan.Nodes) > maxWorkflowNodes {
		return fmt.Errorf("AI JSON 节点数量超过上限：最多 %d 个节点", maxWorkflowNodes)
	}
	seen := map[string]bool{}
	for _, n := range plan.Nodes {
		if strings.TrimSpace(n.TempID) == "" || strings.TrimSpace(n.Title) == "" || strings.TrimSpace(n.NodeType) == "" || strings.TrimSpace(n.Prompt) == "" {
			return errors.New("AI JSON 节点缺少 temp_id/title/node_type/prompt")
		}
		if seen[n.TempID] {
			return fmt.Errorf("AI JSON 存在重复节点 temp_id：%s", n.TempID)
		}
		seen[n.TempID] = true
		if n.Level > maxNodeLevel {
			return fmt.Errorf("AI JSON 节点层级超过上限：最多 %d 层", maxNodeLevel)
		}
		if n.EstimatedTokens > maxEstimatedTokens {
			return fmt.Errorf("AI JSON 节点 %s 的 estimated_tokens 超过上限 %d", n.Title, maxEstimatedTokens)
		}
	}
	for _, edge := range plan.Edges {
		if edge.SourceTempID == "" || edge.TargetTempID == "" {
			return errors.New("AI JSON edge 缺少 source_temp_id 或 target_temp_id")
		}
		if !seen[edge.SourceTempID] || !seen[edge.TargetTempID] {
			return errors.New("AI JSON edge 引用了不存在的节点")
		}
		if edge.SourceTempID == edge.TargetTempID {
			return errors.New("AI JSON edge 不允许节点依赖自身")
		}
	}
	return nil
}

func annotateDangerousOutput(content string) string {
	hits := security.DetectDangerousOutput(content)
	if len(hits) == 0 {
		return content
	}
	return "安全提示：模型输出中检测到潜在危险内容（" + strings.Join(hits, "、") + "）。系统不会自动执行这些命令，请人工审查后再使用。\n\n" + content
}

func friendlyAIError(err error) error {
	return fmt.Errorf("模型调用失败：%s", err.Error())
}

func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func defaultInt(v, fallback int) int {
	if v == 0 {
		return fallback
	}
	return v
}

func boundedTokens(v int) int {
	if v < 0 {
		return 0
	}
	if v > maxEstimatedTokens {
		return maxEstimatedTokens
	}
	return v
}
