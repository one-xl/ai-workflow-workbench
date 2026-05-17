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
	if len(result) != 13 { // 10 + "..."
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
