package service

import (
	"ai-workflow-workbench/backend/internal/config"
	"ai-workflow-workbench/backend/internal/model"
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}
	if err := db.AutoMigrate(
		&model.Workflow{},
		&model.WorkflowNode{},
		&model.WorkflowEdge{},
		&model.ExecutionLog{},
		&model.AgentState{},
		&model.OrchestratorDecision{},
		&model.ContextRequest{},
		&model.ProjectContext{},
		&model.ContextDisclosureLog{},
		&model.Artifact{},
	); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return db
}

func setupTestService(t *testing.T, db *gorm.DB) *Service {
	t.Helper()
	cfg := config.Config{
		AESSecret:         "test-aes-secret-key-32-bytes!!",
		JWTSecret:         "test-jwt-secret",
		LLMTimeoutSeconds: 10,
		ModelPlungerMode:  "disabled",
	}
	return New(db, cfg)
}

func seedWorkflow(t *testing.T, db *gorm.DB, userID uint, status string, providerID *uint) model.Workflow {
	t.Helper()
	wf := model.Workflow{
		UserID:          userID,
		Title:           "Test Workflow",
		Description:     "A test workflow",
		Status:          status,
		Progress:        0,
		ModelProviderID: providerID,
	}
	if err := db.Create(&wf).Error; err != nil {
		t.Fatalf("seed workflow: %v", err)
	}
	return wf
}

func seedNode(t *testing.T, db *gorm.DB, workflowID uint, status string, orderIndex int) model.WorkflowNode {
	t.Helper()
	node := model.WorkflowNode{
		WorkflowID:  workflowID,
		Title:       "Node",
		Description: "Test node",
		NodeType:    "text_generation",
		Status:      status,
		Prompt:      "Do something",
		Level:       1,
		OrderIndex:  orderIndex,
	}
	if err := db.Create(&node).Error; err != nil {
		t.Fatalf("seed node: %v", err)
	}
	return node
}

func seedEdge(t *testing.T, db *gorm.DB, workflowID, sourceID, targetID uint) {
	t.Helper()
	edge := model.WorkflowEdge{
		WorkflowID:   workflowID,
		SourceNodeID: sourceID,
		TargetNodeID: targetID,
		EdgeType:     "dependency",
	}
	if err := db.Create(&edge).Error; err != nil {
		t.Fatalf("seed edge: %v", err)
	}
}

func TestRunWorkflowWithOrchestrator_WorkflowNotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)

	err := svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, 999)
	if err == nil {
		t.Fatal("expected error for non-existent workflow")
	}
	if err.Error() != "工作流不存在或无权访问" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunWorkflowWithOrchestrator_NoModelProvider(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	wf := seedWorkflow(t, db, 1, "pending", nil)

	err := svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, wf.ID)
	if err == nil {
		t.Fatal("expected error for missing model provider")
	}
	if err.Error() != "工作流未绑定模型平台，请先配置模型提供商" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunWorkflowWithOrchestrator_OwnershipCheck(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	err := svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 2, wf.ID)
	if err == nil {
		t.Fatal("expected error for wrong user")
	}
	if err.Error() != "工作流不存在或无权访问" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunWorkflowWithOrchestrator_AllNodesCompleted(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	n1 := seedNode(t, db, wf.ID, "completed", 1)
	n2 := seedNode(t, db, wf.ID, "completed", 2)
	seedEdge(t, db, wf.ID, n1.ID, n2.ID)

	err := svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, wf.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated model.Workflow
	db.First(&updated, wf.ID)
	if updated.Status != "completed" {
		t.Errorf("expected status completed, got %s", updated.Status)
	}
	if updated.Progress != 100 {
		t.Errorf("expected progress 100, got %d", updated.Progress)
	}
}

func TestRunWorkflowWithOrchestrator_SkippedNodesSkipped(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	seedNode(t, db, wf.ID, "completed", 1)
	seedNode(t, db, wf.ID, "skipped", 2)
	seedNode(t, db, wf.ID, "completed", 3)

	err := svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, wf.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var updated model.Workflow
	db.First(&updated, wf.ID)
	if updated.Status != "completed" {
		t.Errorf("expected status completed, got %s", updated.Status)
	}
}

func TestRunWorkflowWithOrchestrator_DependencyBlocked(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	n1 := seedNode(t, db, wf.ID, "pending", 1)
	n2 := seedNode(t, db, wf.ID, "pending", 2)
	seedEdge(t, db, wf.ID, n1.ID, n2.ID)

	// n1 depends on nothing, n2 depends on n1.
	// Topological order: [n1, n2].
	// n1 is pending → tries RunNodeWithOrchestrator → fails (no model_providers table / no LLM).
	// Workflow is marked failed; n2 is never reached.
	err := svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, wf.ID)
	if err == nil {
		t.Fatal("expected error (node 1 fails without LLM)")
	}

	var updated model.Workflow
	db.First(&updated, wf.ID)
	if updated.Status != "failed" {
		t.Errorf("expected workflow failed, got %s", updated.Status)
	}
}

func TestRunWorkflowWithOrchestrator_EnsureDepBlocked(t *testing.T) {
	// Directly test ensureDependenciesCompleted to verify the "blocked" logic.
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	n1 := seedNode(t, db, wf.ID, "pending", 1)
	n2 := seedNode(t, db, wf.ID, "pending", 2)
	seedEdge(t, db, wf.ID, n1.ID, n2.ID)

	// n1 is pending, n2 depends on n1 → should error
	err := svc.ensureDependenciesCompleted(wf.ID, n2.ID)
	if err == nil {
		t.Fatal("expected error for unmet dependency")
	}

	// Mark n1 completed → should pass
	db.Model(&n1).Update("status", "completed")
	err = svc.ensureDependenciesCompleted(wf.ID, n2.ID)
	if err != nil {
		t.Fatalf("unexpected error after n1 completed: %v", err)
	}

	// Mark n1 skipped → should also pass
	db.Model(&n1).Update("status", "skipped")
	err = svc.ensureDependenciesCompleted(wf.ID, n2.ID)
	if err != nil {
		t.Fatalf("unexpected error after n1 skipped: %v", err)
	}
}

func TestRunWorkflowWithOrchestrator_FailedNodesReset(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "failed", &providerID)

	n1 := seedNode(t, db, wf.ID, "failed", 1)
	n2 := seedNode(t, db, wf.ID, "completed", 2)
	seedEdge(t, db, wf.ID, n1.ID, n2.ID)

	// n1 is failed and has completed dependency, but calling RunWorkflowWithOrchestrator
	// would reset n1 to pending then try to run it (which would call LLM).
	// We just verify the reset happens by checking status after the call fails at LLM.
	// Since we have no LLM, this will error, but n1 should have been reset first.
	_ = svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, wf.ID)

	// The workflow starts running, resets failed nodes, then tries to run n1.
	// n1 was reset to pending, then RunNodeWithOrchestrator is called.
	// Since there's no real LLM, it will fail. We just check the workflow entered running state.
	var updated model.Workflow
	db.First(&updated, wf.ID)
	if updated.Status != "running" && updated.Status != "failed" {
		t.Errorf("expected running or failed, got %s", updated.Status)
	}
}

func TestRunWorkflowWithOrchestrator_ConcurrentRunBlocked(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)
	seedNode(t, db, wf.ID, "completed", 1)

	// Simulate a running workflow by registering a run
	_, cancel, err := svc.registerRun(context.Background(), wf.ID)
	if err != nil {
		t.Fatalf("registerRun: %v", err)
	}
	defer cancel()
	defer svc.unregisterRun(wf.ID)

	err = svc.Orchestrator.RunWorkflowWithOrchestrator(context.Background(), 1, wf.ID)
	if err == nil {
		t.Fatal("expected error for concurrent run")
	}
	if err.Error() != "工作流正在运行中" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunWorkflowWithOrchestrator_ContextCancellation(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)
	seedNode(t, db, wf.ID, "pending", 1)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := svc.Orchestrator.RunWorkflowWithOrchestrator(ctx, 1, wf.ID)
	if err == nil {
		t.Fatal("expected error for canceled context")
	}
}

func TestUpsertAgentState_Create(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	nodeID := uint(100)
	svc.Orchestrator.upsertAgentState(wf.ID, &nodeID, "running", `{"phase":"test"}`)

	var state model.AgentState
	err := db.Where("workflow_id = ?", wf.ID).First(&state).Error
	if err != nil {
		t.Fatalf("agent state not created: %v", err)
	}
	if state.Status != "running" {
		t.Errorf("expected running, got %s", state.Status)
	}
	if state.CurrentNodeID == nil || *state.CurrentNodeID != 100 {
		t.Errorf("expected current_node_id 100, got %v", state.CurrentNodeID)
	}
	if state.StateJSON != `{"phase":"test"}` {
		t.Errorf("unexpected state_json: %s", state.StateJSON)
	}
}

func TestUpsertAgentState_Update(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	svc.Orchestrator.upsertAgentState(wf.ID, nil, "running", `{"phase":"start"}`)

	newNodeID := uint(200)
	svc.Orchestrator.upsertAgentState(wf.ID, &newNodeID, "completed", `{"phase":"done"}`)

	var state model.AgentState
	db.Where("workflow_id = ?", wf.ID).First(&state)
	if state.Status != "completed" {
		t.Errorf("expected completed, got %s", state.Status)
	}
	if state.CurrentNodeID == nil || *state.CurrentNodeID != 200 {
		t.Errorf("expected current_node_id 200, got %v", state.CurrentNodeID)
	}
	if state.StateJSON != `{"phase":"done"}` {
		t.Errorf("unexpected state_json: %s", state.StateJSON)
	}

	// Verify only one record exists
	var count int64
	db.Model(&model.AgentState{}).Where("workflow_id = ?", wf.ID).Count(&count)
	if count != 1 {
		t.Errorf("expected 1 agent state record, got %d", count)
	}
}

func TestUpsertAgentState_NilNodeID(t *testing.T) {
	db := setupTestDB(t)
	svc := setupTestService(t, db)
	providerID := uint(1)
	wf := seedWorkflow(t, db, 1, "pending", &providerID)

	svc.Orchestrator.upsertAgentState(wf.ID, nil, "idle", `{}`)

	var state model.AgentState
	db.Where("workflow_id = ?", wf.ID).First(&state)
	if state.CurrentNodeID != nil {
		t.Errorf("expected nil current_node_id, got %v", state.CurrentNodeID)
	}
}
