package exporter

import (
	"ai-workflow-workbench/backend/internal/model"
	"fmt"
	"strings"
)

type ExportFormat string

const (
	FormatMarkdown        ExportFormat = "markdown"
	FormatJSON            ExportFormat = "json"
	FormatDevPlan         ExportFormat = "development_plan"
	FormatVideoPlan       ExportFormat = "video_plan"
	FormatCodeTasks       ExportFormat = "code_tasks"
	FormatTestCases       ExportFormat = "test_cases"
	FormatThesisOutline   ExportFormat = "thesis_outline"
)

func Export(workflow model.Workflow, nodes []model.WorkflowNode, format string) (string, string) {
	switch ExportFormat(format) {
	case FormatDevPlan:
		return "text/markdown; charset=utf-8", DevelopmentPlan(workflow, nodes)
	case FormatVideoPlan:
		return "text/markdown; charset=utf-8", VideoPlan(workflow, nodes)
	case FormatCodeTasks:
		return "text/markdown; charset=utf-8", CodeTasks(workflow, nodes)
	case FormatTestCases:
		return "text/markdown; charset=utf-8", TestCases(workflow, nodes)
	case FormatThesisOutline:
		return "text/markdown; charset=utf-8", ThesisOutline(workflow, nodes)
	default:
		return "text/markdown; charset=utf-8", Markdown(workflow, nodes)
	}
}

func DevelopmentPlan(workflow model.Workflow, nodes []model.WorkflowNode) string {
	var b strings.Builder
	b.WriteString("# 项目开发计划：" + workflow.Title + "\n\n")
	b.WriteString("## 1. 项目背景\n\n" + workflow.Description + "\n\n")
	b.WriteString("## 2. 原始需求\n\n" + workflow.OriginalRequirement + "\n\n")
	b.WriteString("## 3. 任务分解与执行状态\n\n")

	for i, n := range nodes {
		b.WriteString(fmt.Sprintf("### 任务 %d: %s\n\n", i+1, n.Title))
		b.WriteString(fmt.Sprintf("- **类型**: %s\n", n.NodeType))
		b.WriteString(fmt.Sprintf("- **状态**: %s\n", n.Status))
		if n.Description != "" {
			b.WriteString(fmt.Sprintf("- **任务描述**: %s\n", n.Description))
		}
		if n.Output != "" {
			b.WriteString("\n#### 执行结果/产出物\n\n" + n.Output + "\n\n")
		} else {
			b.WriteString("\n_该任务尚未执行或无产出_\n\n")
		}
		b.WriteString("---\n\n")
	}

	b.WriteString("## 4. 总结\n\n本计划由 AI Workflow Workbench 自动生成。")
	return b.String()
}

func VideoPlan(workflow model.Workflow, nodes []model.WorkflowNode) string {
	var b strings.Builder
	b.WriteString("# 视频制作方案：" + workflow.Title + "\n\n")
	b.WriteString("## 方案概述\n\n" + workflow.Description + "\n\n")

	b.WriteString("## 视频脚本与素材规划\n\n")
	for _, n := range nodes {
		if n.Output == "" {
			continue
		}
		b.WriteString(fmt.Sprintf("### [%s] %s\n\n", n.NodeType, n.Title))
		b.WriteString(n.Output + "\n\n")
	}

	b.WriteString("\n---\n*生成自 AI Workflow Workbench*")
	return b.String()
}

func CodeTasks(workflow model.Workflow, nodes []model.WorkflowNode) string {
	var b strings.Builder
	b.WriteString("# 代码任务清单：" + workflow.Title + "\n\n")
	b.WriteString("## 待办事项 (TODO List)\n\n")

	for _, n := range nodes {
		status := "[ ]"
		if n.Status == "completed" {
			status = "[x]"
		} else if n.Status == "skipped" {
			status = "[-]"
		}
		b.WriteString(fmt.Sprintf("%s **%s** (%s)\n", status, n.Title, n.NodeType))
		if n.Description != "" {
			b.WriteString("   > " + n.Description + "\n")
		}
		if n.Output != "" {
			b.WriteString("\n   **实现细节/代码片段**:\n\n   ```\n   " + n.Output + "\n   ```\n\n")
		}
	}
	return b.String()
}

func TestCases(workflow model.Workflow, nodes []model.WorkflowNode) string {
	var b strings.Builder
	b.WriteString("# 测试用例清单：" + workflow.Title + "\n\n")
	b.WriteString("| 编号 | 模块/功能 | 状态 | 测试要点/结果 |\n")
	b.WriteString("| :--- | :--- | :--- | :--- |\n")

	for i, n := range nodes {
		outputShort := n.Output
		if len(outputShort) > 200 {
			outputShort = outputShort[:197] + "..."
		}
		outputShort = strings.ReplaceAll(outputShort, "\n", " ")
		b.WriteString(fmt.Sprintf("| %d | %s | %s | %s |\n", i+1, n.Title, n.Status, outputShort))
	}
	return b.String()
}

func ThesisOutline(workflow model.Workflow, nodes []model.WorkflowNode) string {
	var b strings.Builder
	b.WriteString("# 毕业设计/论文大纲：" + workflow.Title + "\n\n")
	b.WriteString("## 摘要\n\n" + workflow.Description + "\n\n")

	chapterNum := 1
	for _, n := range nodes {
		if n.Level == 1 {
			b.WriteString(fmt.Sprintf("## 第%d章 %s\n\n", chapterNum, n.Title))
			if n.Description != "" {
				b.WriteString(n.Description + "\n\n")
			}
			if n.Output != "" {
				b.WriteString("### 核心内容摘要\n\n" + n.Output + "\n\n")
			}
			chapterNum++
		} else {
			b.WriteString(fmt.Sprintf("### %s\n\n", n.Title))
			if n.Output != "" {
				b.WriteString(n.Output + "\n\n")
			}
		}
	}
	return b.String()
}
