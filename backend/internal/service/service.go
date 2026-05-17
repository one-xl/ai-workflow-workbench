package service

import (
	"ai-workflow-workbench/backend/internal/config"
	"ai-workflow-workbench/backend/internal/dto"
	"ai-workflow-workbench/backend/internal/exporter"
	"ai-workflow-workbench/backend/internal/llm"
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/modelplunger"
	"ai-workflow-workbench/backend/internal/realtime"
	"ai-workflow-workbench/backend/internal/repository"
	"ai-workflow-workbench/backend/internal/security"
	wf "ai-workflow-workbench/backend/internal/workflow"
	"ai-workflow-workbench/backend/pkg/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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

const workflowComplexityPolicy = `
工作流复杂度策略：
1. 先判断任务难度，再决定节点数量，禁止为了形式完整而过度拆解。
2. 简单任务只生成 1 个节点，edges 必须为空，max_once_solvable 必须为 true。简单任务包括：生成一个简单脚本、一个函数、一个单文件示例、一段文案、一个小型 Python/HTML/JS 示例等。
3. 例如“帮我生成一个简单的 python 计算器”只能生成 1 个 code_generation 节点，不能拆成需求分析、编码、测试、总结。
4. 中等任务才生成 2-4 个节点，例如需要先分析再输出、或有多个明确交付物。
5. 大型/困难任务才生成 5 个以上节点，例如全栈应用、系统平台、数据库/API/权限/部署/测试等多模块目标。
6. 每个节点应是一次 LLM 调用可完成的最大合理任务单元。
`

const nodeDecomposeComplexityPolicy = `
节点二次拆解策略：
1. 如果当前节点一次 LLM 调用即可完成，应输出 {"nodes":[],"edges":[]}，不要强行拆解。
2. 不要把简单节点拆成“分析/实现/测试/总结”等形式化流程。
3. 只有当节点包含多个明确子目标、多个交付物、跨模块实现或明显超出单次调用容量时，才拆成 2-6 个子节点。
4. 子节点仍必须是一次 LLM 调用可完成的最大合理任务单元。
`

type Service struct {
	DB                *gorm.DB
	Config            config.Config
	LLM               *llm.Client
	Events            *realtime.Hub
	Context           *ContextService
	Contract          *ContractService
	Orchestrator      *OrchestratorService
	ContextDisclosure *ContextDisclosureService
	Suggestion        *SuggestionService
	QualityGate       *QualityGateService
	runMu             sync.Mutex
	runCancels        map[uint]context.CancelFunc
}

func New(db *gorm.DB, cfg config.Config) *Service {
	s := &Service{
		DB: db, Config: cfg, LLM: llm.New(cfg.LLMTimeoutSeconds, cfg.ModelPlungerMode, cfg.ModelPlungerBaseURL, cfg.ModelPlungerAPIKey, cfg.ModelPlungerTimeoutSeconds),
		Events: realtime.NewHub(), runCancels: map[uint]context.CancelFunc{},
	}
	s.Context = NewContextService(db)
	s.Contract = NewContractService(db)
	s.ContextDisclosure = NewContextDisclosureService(db)
	s.Orchestrator = NewOrchestratorService(db, s.LLM, s)
	s.Suggestion = NewSuggestionService(db)
	s.QualityGate = NewQualityGateService(db)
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
	content, usage, requestRaw, responseRaw, mpResp, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: repository.AnalyzePrompt + workflowComplexityPolicy},
		{Role: "user", Content: req.OriginalRequirement},
	})
	if err != nil {
		s.saveLog(0, nil, &provider.ID, "failed", requestRaw, responseRaw, err.Error(), usage.TotalTokens, start, mpResp)
		return dto.WorkflowDetail{}, friendlyAIError(err)
	}

	plan, err := parsePlanContent(content)
	if err != nil {
		s.saveLog(0, nil, &provider.ID, "failed", requestRaw, []byte(content), err.Error(), usage.TotalTokens, start, mpResp)
		return dto.WorkflowDetail{}, err
	}
	plan = normalizePlanComplexity(plan, req.OriginalRequirement)
	if err := validatePlan(plan); err != nil {
		s.saveLog(0, nil, &provider.ID, "failed", requestRaw, []byte(content), err.Error(), usage.TotalTokens, start, mpResp)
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
		s.saveLog(detail.Workflow.ID, nil, &provider.ID, "failed", requestRaw, responseRaw, err.Error(), usage.TotalTokens, start, mpResp)
		return dto.WorkflowDetail{}, err
	}
	s.saveLog(detail.Workflow.ID, nil, &provider.ID, "completed", requestRaw, responseRaw, "", usage.TotalTokens, start, mpResp)

	// Initialize default contexts
	s.InitDefaultContexts(detail.Workflow.ID)

	return detail, nil
}

func (s *Service) InitDefaultContexts(workflowID uint) {
	techStack := map[string]interface{}{
		"backend_language":   "Go",
		"backend_framework":  "Gin",
		"frontend_framework": "Vue 3",
		"database":           "SQLite",
		"orm":                "GORM",
		"api_style":          "RESTful",
	}
	v, _ := json.Marshal(techStack)
	s.Context.SaveContext(workflowID, "global", "global", "tech_stack", string(v), true, nil)

	responseFormat := map[string]interface{}{
		"success": map[string]interface{}{"code": 0, "message": "success", "data": map[string]interface{}{}},
		"error":   map[string]interface{}{"code": "non_zero", "message": "error message", "data": nil},
	}
	v, _ = json.Marshal(responseFormat)
	s.Context.SaveContext(workflowID, "global", "global", "unified_response", string(v), true, nil)

	namingRule := map[string]interface{}{
		"database":          "snake_case",
		"json":              "snake_case",
		"go_struct":         "PascalCase",
		"frontend_variable": "camelCase",
		"api_path":          "kebab-case or plural resource style",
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

	chatProviderID := ""
	chatModelItemID := ""
	if configuredProviderID, ok := configuredProviderPreference(node.PreferredProviderID); ok {
		if configuredProvider, configuredAPIKey, providerErr := s.providerWithKey(userID, configuredProviderID); providerErr == nil {
			provider = configuredProvider
			apiKey = configuredAPIKey
			if strings.TrimSpace(node.PreferredModelItemID) != "" {
				provider.DefaultModel = strings.TrimSpace(node.PreferredModelItemID)
			}
			node.ActualProviderID = node.PreferredProviderID
			node.ActualModelItemID = node.PreferredModelItemID
			node.ActualModel = provider.DefaultModel
			node.ModelSelectionReason = "使用节点指定的已配置模型"
			s.DB.Model(&node).Updates(map[string]interface{}{
				"actual_provider_id":     node.ActualProviderID,
				"actual_model_item_id":   node.ActualModelItemID,
				"actual_model":           node.ActualModel,
				"model_selection_reason": node.ModelSelectionReason,
			})
		}
	} else if s.Config.ModelPlungerMode == "remote" {
		capability := nodeTypeToCapability(node.NodeType)
		selectReq := modelplunger.ModelSelectRequest{
			RequiredCapabilities: []string{capability},
			Caller:               fmt.Sprintf("node_%d", node.ID),
		}
		if node.PreferredProviderID != "" {
			selectReq.PreferredProviderID = modelPlungerProviderPreference(node.PreferredProviderID)
		}
		if node.PreferredModelItemID != "" {
			selectReq.PreferredModelItemID = node.PreferredModelItemID
		}
		selectResp, selectErr := s.LLM.ModelPlungerClient.SelectModel(ctx, selectReq)
		if selectErr == nil {
			node.ActualProviderID = selectResp.ProviderID
			node.ActualModelItemID = selectResp.ModelItemID
			node.ActualModel = selectResp.Model
			node.ModelSelectionReason = selectResp.Reason
			provider.DefaultModel = selectResp.Model
			chatProviderID = node.ActualProviderID
			chatModelItemID = node.ActualModelItemID
			s.DB.Model(&node).Updates(map[string]interface{}{
				"actual_provider_id":     node.ActualProviderID,
				"actual_model_item_id":   node.ActualModelItemID,
				"actual_model":           node.ActualModel,
				"model_selection_reason": node.ModelSelectionReason,
			})
		}
	}

	content, usage, _, responseRaw, mpResp, err := s.LLM.ChatSelected(ctx, provider.BaseURL, provider.EndpointPath, apiKey, chatProviderID, chatModelItemID, provider.DefaultModel, []llm.Message{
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
	s.saveLog(workflowID, &node.ID, &provider.ID, status, []byte(logMsg), responseRaw, errText, usage.TotalTokens, start, mpResp)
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
			GeneratedBy: "internal_llm", ExecutorType: "internal_llm",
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
	s.saveLog(workflowID, &node.ID, nil, "skipped", nil, nil, "用户手动跳过节点", 0, time.Now(), nil)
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
	if isSimpleRequirement(workflow.OriginalRequirement) || isSimpleRequirement(node.Title+" "+node.Description+" "+node.Prompt) {
		return nil, errors.New("当前任务较简单，适合单节点直接完成，不建议继续拆分")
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
	content, usage, requestRaw, responseRaw, mpResp, err := s.LLM.Chat(ctx, provider.BaseURL, provider.EndpointPath, apiKey, provider.DefaultModel, []llm.Message{
		{Role: "system", Content: repository.DecomposePrompt + nodeDecomposeComplexityPolicy},
		{Role: "user", Content: fmt.Sprintf("原始需求：%s\n待拆分节点：%s\n描述：%s\nPrompt：%s", workflow.OriginalRequirement, node.Title, node.Description, node.Prompt)},
	})
	if err != nil {
		s.saveLog(workflowID, &node.ID, &provider.ID, "failed", requestRaw, responseRaw, err.Error(), usage.TotalTokens, start, mpResp)
		return nil, friendlyAIError(err)
	}
	plan, err := parseAndValidateDecomposePlan(content)
	if err != nil {
		s.saveLog(workflowID, &node.ID, &provider.ID, "failed", requestRaw, []byte(content), err.Error(), usage.TotalTokens, start, mpResp)
		return nil, err
	}
	if len(plan.Nodes) == 0 {
		s.saveLog(workflowID, &node.ID, &provider.ID, "completed", requestRaw, responseRaw, "模型判断该节点无需继续拆分", usage.TotalTokens, start, mpResp)
		return []model.WorkflowNode{}, nil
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
	s.saveLog(workflowID, &node.ID, &provider.ID, "completed", requestRaw, responseRaw, "", usage.TotalTokens, start, mpResp)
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

func (s *Service) saveLog(workflowID uint, nodeID *uint, providerID *uint, status string, req []byte, resp []byte, errMsg string, usage int, start time.Time, mpResp *modelplunger.ModelPlungerChatResponse) {
	log := model.ExecutionLog{
		WorkflowID: workflowID, NodeID: nodeID, ModelProviderID: providerID,
		RequestPayload:  security.TruncateForLog(string(req)),
		ResponsePayload: security.TruncateForLog(string(resp)),
		Status:          status, ErrorMessage: security.TruncateForLog(errMsg),
		TokenUsage: usage, DurationMS: time.Since(start).Milliseconds(),
	}

	if mpResp != nil {
		log.Source = "model_plunger"
		log.ProviderID = mpResp.ProviderID
		log.ModelItemID = mpResp.ModelItemID
		log.Model = mpResp.Model
		log.LatencyMS = mpResp.LatencyMS
		log.InputTokens = mpResp.Usage.InputTokens
		log.OutputTokens = mpResp.Usage.OutputTokens
		log.TotalTokens = mpResp.Usage.TotalTokens
		log.Diagnosis = mpResp.Diagnosis
		if mpResp.StandardizedError != nil {
			errJSON, _ := json.Marshal(mpResp.StandardizedError)
			log.StandardizedErrorJSON = string(errJSON)
		}
	}

	s.DB.Create(&log)
}

func nodeTypeToCapability(nodeType string) string {
	mapping := map[string]string{
		"orchestrator":         "reasoning",
		"requirement_analysis": "reasoning",
		"planning":             "reasoning",
		"text_generation":      "creative",
		"image_prompt":         "creative",
		"video_script":         "creative",
		"code_generation":      "code",
		"test_case_generation": "code",
		"contract_check":       "reasoning",
		"context_summarizer":   "reasoning",
		"review":               "reasoning",
	}
	if cap, ok := mapping[nodeType]; ok {
		return cap
	}
	return "general"
}

func configuredProviderPreference(value string) (uint, bool) {
	const prefix = "configured:"
	if !strings.HasPrefix(value, prefix) {
		return 0, false
	}
	id, err := strconv.ParseUint(strings.TrimPrefix(value, prefix), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func modelPlungerProviderPreference(value string) string {
	return strings.TrimPrefix(value, "mp:")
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
	plan, err := parsePlanContent(content)
	if err != nil {
		return plan, err
	}
	return plan, validatePlan(plan)
}

func parsePlanContent(content string) (dto.AIWorkflowPlan, error) {
	var plan dto.AIWorkflowPlan
	if err := json.Unmarshal([]byte(utils.StripJSONFence(content)), &plan); err != nil {
		return plan, errors.New("AI 返回内容不是合法 JSON，请调整模型或重试")
	}
	return plan, nil
}

func parseAndValidateDecomposePlan(content string) (dto.AIWorkflowPlan, error) {
	var plan dto.AIWorkflowPlan
	if err := json.Unmarshal([]byte(utils.StripJSONFence(content)), &plan); err != nil {
		return plan, errors.New("AI 返回内容不是合法 JSON，请调整模型或重试")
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

func normalizePlanComplexity(plan dto.AIWorkflowPlan, requirement string) dto.AIWorkflowPlan {
	if !isSimpleRequirement(requirement) {
		return plan
	}
	if len(plan.Nodes) == 1 {
		plan.Nodes[0].MaxOnceSolvable = true
		plan.Nodes[0].Level = defaultInt(plan.Nodes[0].Level, 1)
		plan.Nodes[0].OrderIndex = defaultInt(plan.Nodes[0].OrderIndex, 1)
		plan.Edges = []dto.AIEdge{}
		return plan
	}
	return singleNodePlan(plan, requirement)
}

func singleNodePlan(plan dto.AIWorkflowPlan, requirement string) dto.AIWorkflowPlan {
	title := strings.TrimSpace(plan.Workflow.Title)
	if title == "" {
		title = "一次性完成任务"
	}
	description := strings.TrimSpace(plan.Workflow.Description)
	if description == "" {
		description = "该需求较简单，适合由一个工作单元直接完成。"
	}

	var next dto.AIWorkflowPlan
	next.Workflow.Title = title
	next.Workflow.Description = description
	next.Nodes = []dto.AINode{
		{
			TempID:          "node_1",
			Title:           title,
			Description:     "直接完成用户提出的简单任务，输出可用结果。",
			NodeType:        inferSimpleNodeType(requirement),
			Level:           1,
			Prompt:          "直接完成用户需求。保持实现简洁、可运行、无过度工程化；如生成代码，输出完整代码和必要的运行说明。",
			Input:           requirement,
			EstimatedTokens: 1200,
			MaxOnceSolvable: true,
			OrderIndex:      1,
		},
	}
	next.Edges = []dto.AIEdge{}
	return next
}

func isSimpleRequirement(requirement string) bool {
	text := strings.ToLower(strings.TrimSpace(requirement))
	runeCount := len([]rune(text))
	if text == "" || runeCount > 120 {
		return false
	}

	complexHints := []string{
		"系统", "平台", "全栈", "前后端", "数据库", "登录", "权限", "支付", "部署", "监控", "多用户", "多角色",
		"微服务", "架构", "后台管理", "电商", "crm", "saas", "app", "网站", "dashboard", "api",
	}
	for _, hint := range complexHints {
		if strings.Contains(text, hint) {
			return false
		}
	}

	simpleHints := []string{
		"简单", "基础", "小", "写一个", "生成一个", "做一个", "帮我写", "帮我生成", "hello world",
		"计算器", "calculator", "脚本", "函数", "示例", "demo", "python", "html", "单文件",
	}
	for _, hint := range simpleHints {
		if strings.Contains(text, hint) {
			return true
		}
	}
	return runeCount <= 60
}

func inferSimpleNodeType(requirement string) string {
	text := strings.ToLower(requirement)
	if strings.Contains(text, "代码") || strings.Contains(text, "python") || strings.Contains(text, "javascript") || strings.Contains(text, "html") || strings.Contains(text, "脚本") || strings.Contains(text, "函数") {
		return "code_generation"
	}
	if strings.Contains(text, "测试") {
		return "test_case_generation"
	}
	if strings.Contains(text, "图片") || strings.Contains(text, "提示词") {
		return "image_prompt"
	}
	return "text_generation"
}

func annotateDangerousOutput(content string) string {
	hits := security.DetectDangerousOutput(content)
	if len(hits) == 0 {
		return content
	}
	return "安全提示：模型输出中检测到潜在危险内容（" + strings.Join(hits, "、") + "）。系统不会自动执行这些命令，请人工审查后再使用。\n\n" + content
}

func friendlyAIError(err error) error {
	msg := err.Error()
	cat := categorizeError(msg)
	return fmt.Errorf("%s：%s", cat.UserMessage, msg)
}

type errorCategory struct {
	Code         string
	UserMessage  string
	RecoveryHint string
}

func categorizeError(msg string) errorCategory {
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "401") || strings.Contains(lower, "unauthorized") || strings.Contains(lower, "invalid api key") || strings.Contains(lower, "authentication"):
		return errorCategory{"auth_failed", "模型平台认证失败", "请检查 API Key 是否正确、是否过期，或在模型管理页面重新配置。"}
	case strings.Contains(lower, "429") || strings.Contains(lower, "rate limit") || strings.Contains(lower, "too many requests"):
		return errorCategory{"rate_limited", "请求频率超限", "请稍后重试，或在模型马桶塞中切换到其他平台。"}
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded") || strings.Contains(lower, "context deadline"):
		return errorCategory{"timeout", "模型调用超时", "请检查网络连接，或增加超时时间后重试。"}
	case strings.Contains(lower, "402") || strings.Contains(lower, "insufficient") || strings.Contains(lower, "quota"):
		return errorCategory{"quota_exceeded", "模型平台额度不足", "请充值或切换到其他平台。"}
	case strings.Contains(lower, "500") || strings.Contains(lower, "502") || strings.Contains(lower, "503") || strings.Contains(lower, "internal server error"):
		return errorCategory{"server_error", "模型平台服务异常", "请稍后重试，或切换到其他平台。"}
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "no such host") || strings.Contains(lower, "network"):
		return errorCategory{"network_error", "网络连接失败", "请检查模型平台地址是否正确、网络是否可达。"}
	case strings.Contains(lower, "model not found") || strings.Contains(lower, "does not exist"):
		return errorCategory{"model_not_found", "指定模型不存在", "请在模型管理页面检查模型名称是否正确。"}
	default:
		return errorCategory{"unknown", "模型调用失败", "请查看执行日志获取详细错误信息。"}
	}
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
