package service

import (
	"ai-workflow-workbench/backend/internal/model"
	"ai-workflow-workbench/backend/internal/security"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type QualityGateService struct {
	DB *gorm.DB
}

func NewQualityGateService(db *gorm.DB) *QualityGateService {
	return &QualityGateService{DB: db}
}

// RunQualityGate performs all checks on a workflow and returns the result with issues.
func (s *QualityGateService) RunQualityGate(workflowID uint) (*model.QualityGateResult, []model.QualityGateIssue, error) {
	var workflow model.Workflow
	if err := s.DB.First(&workflow, workflowID).Error; err != nil {
		return nil, nil, err
	}

	var nodes []model.WorkflowNode
	s.DB.Where("workflow_id = ?", workflowID).Order("order_index asc").Find(&nodes)

	var edges []model.WorkflowEdge
	s.DB.Where("workflow_id = ?", workflowID).Find(&edges)

	var artifacts []model.Artifact
	s.DB.Where("workflow_id = ?", workflowID).Find(&artifacts)

	var externalEvents []model.ExternalEvent
	s.DB.Where("workflow_id = ? AND event_type IN ?", workflowID,
		[]string{"external_writeback_warning", "external_access_rejected", "external_writeback_rejected"}).
		Order("created_at desc").Limit(50).Find(&externalEvents)

	var contractChanges []model.ContractChange
	s.DB.Where("workflow_id = ?", workflowID).Find(&contractChanges)

	var issues []model.QualityGateIssue

	// Check 1: Required nodes completed
	issues = append(issues, s.checkNodeCompletion(workflowID, nodes)...)

	// Check 2: Contract issues (high/critical)
	issues = append(issues, s.checkContractIssues(workflowID, nodes)...)

	// Check 3: Dangerous command warnings
	issues = append(issues, s.checkDangerousWarnings(workflowID, externalEvents)...)

	// Check 4: Artifact existence
	issues = append(issues, s.checkArtifactsExist(workflowID, nodes, artifacts)...)

	// Check 5: Self-optimization status
	issues = append(issues, s.checkSelfOptimization(workflowID, workflow, nodes)...)

	// Check 6: Blocking issues
	issues = append(issues, s.checkBlockingIssues(workflowID, nodes)...)

	// Check 7: Node output validation
	issues = append(issues, s.checkNodeOutputValidation(workflowID, nodes)...)

	// Determine overall status
	status := "pass"
	for _, issue := range issues {
		if issue.Severity == "critical" || issue.Severity == "high" {
			status = "fail"
			break
		}
	}

	result := &model.QualityGateResult{
		WorkflowID: workflowID,
		Status:     status,
		IssueCount: len(issues),
		RanAt:      time.Now(),
	}

	// Save result and issues in transaction
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(result).Error; err != nil {
			return err
		}
		for i := range issues {
			issues[i].ResultID = result.ID
			issues[i].WorkflowID = workflowID
			if err := tx.Create(&issues[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return result, issues, nil
}

// GetLatestResult returns the most recent quality gate result for a workflow.
func (s *QualityGateService) GetLatestResult(workflowID uint) (*model.QualityGateResult, error) {
	var result model.QualityGateResult
	if err := s.DB.Where("workflow_id = ?", workflowID).Order("ran_at desc").First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

// GetIssues returns all issues for a quality gate result.
func (s *QualityGateService) GetIssues(resultID uint) ([]model.QualityGateIssue, error) {
	var issues []model.QualityGateIssue
	if err := s.DB.Where("result_id = ?", resultID).Order("severity asc, created_at asc").Find(&issues).Error; err != nil {
		return nil, err
	}
	return issues, nil
}

// GetIssuesByWorkflow returns all unresolved issues for a workflow.
func (s *QualityGateService) GetIssuesByWorkflow(workflowID uint) ([]model.QualityGateIssue, error) {
	var issues []model.QualityGateIssue
	if err := s.DB.Where("workflow_id = ? AND resolved = ?", workflowID, false).
		Order("severity asc, created_at asc").Find(&issues).Error; err != nil {
		return nil, err
	}
	return issues, nil
}

// ForcePass marks a quality gate result as force-passed with a reason.
func (s *QualityGateService) ForcePass(resultID uint, reason, forcedBy string) error {
	return s.DB.Model(&model.QualityGateResult{}).Where("id = ?", resultID).Updates(map[string]interface{}{
		"status":      "force_passed",
		"force_reason": reason,
		"forced_by":   forcedBy,
		"force_at":    time.Now(),
	}).Error
}

// ResolveIssue marks a specific issue as resolved.
func (s *QualityGateService) ResolveIssue(issueID uint, resolvedBy string) error {
	return s.DB.Model(&model.QualityGateIssue{}).Where("id = ?", issueID).Updates(map[string]interface{}{
		"resolved":   true,
		"resolved_at": time.Now(),
		"resolved_by": resolvedBy,
	}).Error
}

// --- Individual check functions ---

func (s *QualityGateService) checkNodeCompletion(workflowID uint, nodes []model.WorkflowNode) []model.QualityGateIssue {
	var issues []model.QualityGateIssue
	for _, node := range nodes {
		if node.Status == "pending" || node.Status == "running" || node.Status == "failed" || node.Status == "blocked" {
			severity := "medium"
			if node.Status == "failed" {
				severity = "high"
			}
			if node.Status == "blocked" {
				severity = "critical"
			}
			issues = append(issues, model.QualityGateIssue{
				Category:    "node_incomplete",
				Severity:    severity,
				Title:       fmt.Sprintf("节点「%s」未完成", node.Title),
				Description: fmt.Sprintf("节点状态为 %s，需要在交付前完成或跳过。", node.Status),
				NodeID:      &node.ID,
			})
		}
	}
	return issues
}

func (s *QualityGateService) checkContractIssues(workflowID uint, nodes []model.WorkflowNode) []model.QualityGateIssue {
	var issues []model.QualityGateIssue
	for _, node := range nodes {
		if node.ContractCheckStatus == "warning" {
			issues = append(issues, model.QualityGateIssue{
				Category:    "contract_issue",
				Severity:    "high",
				Title:       fmt.Sprintf("节点「%s」契约检查警告", node.Title),
				Description: fmt.Sprintf("契约检查发现警告，需要在交付前修复。结果：%s", security.TruncateForLog(node.ContractCheckResultJSON)),
				NodeID:      &node.ID,
			})
		} else if node.ContractCheckStatus == "failed" {
			issues = append(issues, model.QualityGateIssue{
				Category:    "contract_issue",
				Severity:    "critical",
				Title:       fmt.Sprintf("节点「%s」契约检查失败", node.Title),
				Description: fmt.Sprintf("契约检查失败，必须在交付前修复。结果：%s", security.TruncateForLog(node.ContractCheckResultJSON)),
				NodeID:      &node.ID,
			})
		}
	}
	return issues
}

func (s *QualityGateService) checkDangerousWarnings(workflowID uint, events []model.ExternalEvent) []model.QualityGateIssue {
	var issues []model.QualityGateIssue
	for _, event := range events {
		if event.EventType == "external_writeback_warning" {
			msg := event.Message
			if len(msg) > 200 {
				msg = msg[:200] + "..."
			}
			issues = append(issues, model.QualityGateIssue{
				Category:    "dangerous_warning",
				Severity:    "medium",
				Title:       "检测到危险命令警告",
				Description: fmt.Sprintf("外部回写中检测到潜在危险命令：%s", msg),
				NodeID:      event.NodeID,
			})
		}
	}
	return issues
}

func (s *QualityGateService) checkArtifactsExist(workflowID uint, nodes []model.WorkflowNode, artifacts []model.Artifact) []model.QualityGateIssue {
	var issues []model.QualityGateIssue

	// Check if any artifacts exist at all
	if len(artifacts) == 0 {
		// Only warn if there are completed nodes that should have produced artifacts
		hasCompletedCodeNode := false
		for _, node := range nodes {
			if node.Status == "completed" && (node.NodeType == "code_generation" || node.NodeType == "test_case_generation") {
				hasCompletedCodeNode = true
				break
			}
		}
		if hasCompletedCodeNode {
			issues = append(issues, model.QualityGateIssue{
				Category:    "no_artifact",
				Severity:    "medium",
				Title:       "交付中心无产物",
				Description: "存在已完成的代码/测试节点，但交付中心没有任何产物。建议检查节点执行是否正确生成了产物。",
			})
		}
	}

	return issues
}

func (s *QualityGateService) checkSelfOptimization(workflowID uint, workflow model.Workflow, nodes []model.WorkflowNode) []model.QualityGateIssue {
	var issues []model.QualityGateIssue

	// If there are failed nodes and no self-optimization has been triggered
	hasFailed := false
	for _, node := range nodes {
		if node.Status == "failed" {
			hasFailed = true
			break
		}
	}

	if hasFailed && workflow.Status != "completed" {
		issues = append(issues, model.QualityGateIssue{
			Category:    "self_optimization_pending",
			Severity:    "low",
			Title:       "存在失败节点，建议执行自优化",
			Description: "工作流中存在失败节点，建议执行自优化循环修复后再交付，或用户确认跳过。",
		})
	}

	return issues
}

func (s *QualityGateService) checkBlockingIssues(workflowID uint, nodes []model.WorkflowNode) []model.QualityGateIssue {
	var issues []model.QualityGateIssue
	for _, node := range nodes {
		if node.Status == "blocked" {
			issues = append(issues, model.QualityGateIssue{
				Category:    "blocking_issue",
				Severity:    "critical",
				Title:       fmt.Sprintf("节点「%s」被阻塞", node.Title),
				Description: "节点因依赖未满足而被阻塞，必须在交付前解决依赖问题。",
				NodeID:      &node.ID,
			})
		}
	}
	return issues
}

func (s *QualityGateService) checkNodeOutputValidation(workflowID uint, nodes []model.WorkflowNode) []model.QualityGateIssue {
	var issues []model.QualityGateIssue
	for _, node := range nodes {
		if node.Status == "completed" && node.OutputValidationStatus == "warning" {
			issues = append(issues, model.QualityGateIssue{
				Category:    "dangerous_warning",
				Severity:    "medium",
				Title:       fmt.Sprintf("节点「%s」输出验证警告", node.Title),
				Description: "节点输出被标记为警告状态，可能包含需要人工审查的内容。",
				NodeID:      &node.ID,
			})
		}
	}
	return issues
}

// buildCategorySummary builds a human-readable summary of issues grouped by category.
func BuildCategorySummary(issues []model.QualityGateIssue) map[string]int {
	summary := map[string]int{}
	for _, issue := range issues {
		summary[issue.Category]++
	}
	return summary
}

// HasCriticalIssues checks if any issues are critical or high severity.
func HasCriticalIssues(issues []model.QualityGateIssue) bool {
	for _, issue := range issues {
		if issue.Severity == "critical" || issue.Severity == "high" {
			return true
		}
	}
	return false
}

// IssueCategoryLabel returns a human-readable label for an issue category.
func IssueCategoryLabel(category string) string {
	labels := map[string]string{
		"node_incomplete":          "节点未完成",
		"contract_issue":          "契约问题",
		"dangerous_warning":       "危险命令警告",
		"no_artifact":             "缺少产物",
		"blocking_issue":          "阻塞问题",
		"self_optimization_pending": "待自优化",
	}
	if label, ok := labels[category]; ok {
		return label
	}
	return category
}

// IssueSeverityLabel returns a human-readable label for severity.
func IssueSeverityLabel(severity string) string {
	labels := map[string]string{
		"critical": "严重",
		"high":     "高",
		"medium":   "中",
		"low":      "低",
		"info":     "信息",
	}
	if label, ok := labels[severity]; ok {
		return label
	}
	return severity
}

// TruncateForDisplay truncates a string for display purposes.
func TruncateForDisplay(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
