package workflow

import (
	"ai-workflow-workbench/backend/internal/model"
	"testing"
)

func TestTopologicalStrict(t *testing.T) {
	nodes := []model.WorkflowNode{
		{ID: 1, Title: "Node 1"},
		{ID: 2, Title: "Node 2"},
		{ID: 3, Title: "Node 3"},
	}
	edges := []model.WorkflowEdge{
		{SourceNodeID: 1, TargetNodeID: 2},
		{SourceNodeID: 2, TargetNodeID: 3},
	}

	result, err := TopologicalStrict(nodes, edges)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(result) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(result))
	}
	if result[0].ID != 1 || result[1].ID != 2 || result[2].ID != 3 {
		t.Errorf("Incorrect order: %v", result)
	}

	// Test Cycle
	edges = append(edges, model.WorkflowEdge{SourceNodeID: 3, TargetNodeID: 1})
	_, err = TopologicalStrict(nodes, edges)
	if err != ErrCycleDetected {
		t.Errorf("Expected ErrCycleDetected, got %v", err)
	}
}
