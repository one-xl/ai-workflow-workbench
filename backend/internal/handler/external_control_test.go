package handler

import (
	"ai-workflow-workbench/backend/internal/model"
	"testing"
)

func TestNodeIDOrDefault(t *testing.T) {
	var nilPtr *uint
	if nodeIDOrDefault(nilPtr) != 0 {
		t.Error("expected 0 for nil pointer")
	}
	v := uint(42)
	if nodeIDOrDefault(&v) != 42 {
		t.Error("expected 42")
	}
}

func TestTruncateString(t *testing.T) {
	if truncateString("short", 10) != "short" {
		t.Error("expected unchanged")
	}
	long := "this is a very long string that should be truncated"
	result := truncateString(long, 10)
	if len(result) != 13 {
		t.Errorf("expected 13 chars, got %d", len(result))
	}
	if result != "this is a ..." {
		t.Errorf("unexpected result: %s", result)
	}
}

func TestAllNodesCompletedOrSkipped(t *testing.T) {
	nodes := []model.WorkflowNode{
		{Status: "completed"},
		{Status: "skipped"},
	}
	if !allNodesCompletedOrSkipped(nodes) {
		t.Error("expected true for all completed/skipped")
	}

	nodes2 := []model.WorkflowNode{
		{Status: "completed"},
		{Status: "pending"},
	}
	if allNodesCompletedOrSkipped(nodes2) {
		t.Error("expected false for mixed statuses")
	}

	if allNodesCompletedOrSkipped(nil) {
		t.Error("expected false for empty slice")
	}
}

func TestWouldCreateCycle_NoCycle(t *testing.T) {
	edges := []model.WorkflowEdge{
		{SourceNodeID: 1, TargetNodeID: 2},
		{SourceNodeID: 2, TargetNodeID: 3},
	}
	if wouldCreateCycle(edges, 3, 4) {
		t.Error("expected no cycle when adding 3->4")
	}
}

func TestWouldCreateCycle_DirectCycle(t *testing.T) {
	edges := []model.WorkflowEdge{
		{SourceNodeID: 1, TargetNodeID: 2},
	}
	if !wouldCreateCycle(edges, 2, 1) {
		t.Error("expected cycle when adding 2->1")
	}
}

func TestWouldCreateCycle_IndirectCycle(t *testing.T) {
	edges := []model.WorkflowEdge{
		{SourceNodeID: 1, TargetNodeID: 2},
		{SourceNodeID: 2, TargetNodeID: 3},
	}
	if !wouldCreateCycle(edges, 3, 1) {
		t.Error("expected cycle when adding 3->1 (indirect)")
	}
}

func TestWouldCreateCycle_EmptyEdges(t *testing.T) {
	edges := []model.WorkflowEdge{}
	if wouldCreateCycle(edges, 1, 2) {
		t.Error("expected no cycle on empty graph")
	}
}

func TestWouldCreateCycle_ComplexGraph(t *testing.T) {
	edges := []model.WorkflowEdge{
		{SourceNodeID: 1, TargetNodeID: 2},
		{SourceNodeID: 1, TargetNodeID: 3},
		{SourceNodeID: 2, TargetNodeID: 4},
		{SourceNodeID: 3, TargetNodeID: 4},
	}
	if wouldCreateCycle(edges, 4, 5) {
		t.Error("expected no cycle when adding 4->5")
	}
	if !wouldCreateCycle(edges, 4, 1) {
		t.Error("expected cycle when adding 4->1")
	}
	if !wouldCreateCycle(edges, 4, 2) {
		t.Error("expected cycle when adding 4->2")
	}
}
