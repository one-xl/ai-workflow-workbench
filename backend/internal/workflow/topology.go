package workflow

import "ai-workflow-workbench/backend/internal/model"

func Topological(nodes []model.WorkflowNode, edges []model.WorkflowEdge) []model.WorkflowNode {
	result, err := TopologicalStrict(nodes, edges)
	if err != nil {
		return nodes
	}
	return result
}
