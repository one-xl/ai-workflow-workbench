package exporter

import (
	"ai-workflow-workbench/backend/internal/model"
	"fmt"
	"strings"
)

func Markdown(workflow model.Workflow, nodes []model.WorkflowNode) string {
	var b strings.Builder
	b.WriteString("# " + workflow.Title + "\n\n")
	b.WriteString(workflow.Description + "\n\n")
	b.WriteString("## 原始需求\n\n" + workflow.OriginalRequirement + "\n\n")
	b.WriteString("## 工作流结果\n\n")
	for _, n := range nodes {
		prefix := strings.Repeat("#", min(n.Level+2, 6))
		b.WriteString(fmt.Sprintf("%s %s\n\n", prefix, n.Title))
		b.WriteString("**状态：** " + n.Status + "\n\n")
		if n.Description != "" {
			b.WriteString(n.Description + "\n\n")
		}
		if n.Output != "" {
			b.WriteString(n.Output + "\n\n")
		} else {
			b.WriteString("_暂无输出_\n\n")
		}
	}
	return b.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
