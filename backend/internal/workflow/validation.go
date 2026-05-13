package workflow

import (
	"ai-workflow-workbench/backend/internal/model"
	"errors"
)

var ErrCycleDetected = errors.New("工作流存在循环依赖，请重新拆解或调整节点连线")

func ValidateDAG(nodes []model.WorkflowNode, edges []model.WorkflowEdge) error {
	_, err := TopologicalStrict(nodes, edges)
	return err
}

func TopologicalStrict(nodes []model.WorkflowNode, edges []model.WorkflowEdge) ([]model.WorkflowNode, error) {
	byID := map[uint]model.WorkflowNode{}
	inDegree := map[uint]int{}
	graph := map[uint][]uint{}
	for _, n := range nodes {
		byID[n.ID] = n
		inDegree[n.ID] = 0
	}
	for _, e := range edges {
		if _, ok := byID[e.SourceNodeID]; !ok {
			continue
		}
		if _, ok := byID[e.TargetNodeID]; !ok {
			continue
		}
		graph[e.SourceNodeID] = append(graph[e.SourceNodeID], e.TargetNodeID)
		inDegree[e.TargetNodeID]++
	}
	queue := make([]uint, 0)
	for _, n := range nodes {
		if inDegree[n.ID] == 0 {
			queue = append(queue, n.ID)
		}
	}
	result := make([]model.WorkflowNode, 0, len(nodes))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		result = append(result, byID[id])
		for _, next := range graph[id] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(result) != len(nodes) {
		return nil, ErrCycleDetected
	}
	return result, nil
}
