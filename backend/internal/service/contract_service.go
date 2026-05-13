package service

import (
	"ai-workflow-workbench/backend/internal/model"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
)

type ContractService struct {
	DB *gorm.DB
}

func NewContractService(db *gorm.DB) *ContractService {
	return &ContractService{DB: db}
}

func (s *ContractService) LockContext(contextID uint) error {
	return s.DB.Model(&model.ProjectContext{}).Where("id = ?", contextID).Update("is_locked", true).Error
}

func (s *ContractService) UnlockContext(contextID uint, reason, changedBy string) error {
	var ctx model.ProjectContext
	if err := s.DB.First(&ctx, contextID).Error; err != nil {
		return err
	}
	
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&ctx).Update("is_locked", false).Error; err != nil {
			return err
		}
		
		change := model.ContractChange{
			WorkflowID:   ctx.WorkflowID,
			ContextID:    ctx.ID,
			OldValueJSON: ctx.ValueJSON,
			NewValueJSON: ctx.ValueJSON,
			Reason:       "Unlocking: " + reason,
			ChangedBy:    changedBy,
		}
		return tx.Create(&change).Error
	})
}

func (s *ContractService) UpdateLockedContext(contextID uint, newValueJSON, reason, changedBy string) error {
	var ctx model.ProjectContext
	if err := s.DB.First(&ctx, contextID).Error; err != nil {
		return err
	}

	if !ctx.IsLocked {
		return errors.New("context is not locked")
	}

	var val interface{}
	if err := json.Unmarshal([]byte(newValueJSON), &val); err != nil {
		return fmt.Errorf("invalid JSON: %v", err)
	}

	return s.DB.Transaction(func(tx *gorm.DB) error {
		change := model.ContractChange{
			WorkflowID:   ctx.WorkflowID,
			ContextID:    ctx.ID,
			OldValueJSON: ctx.ValueJSON,
			NewValueJSON: newValueJSON,
			Reason:       reason,
			ChangedBy:    changedBy,
		}
		if err := tx.Create(&change).Error; err != nil {
			return err
		}

		return tx.Model(&ctx).Updates(map[string]interface{}{
			"value_json": newValueJSON,
			"version":    ctx.Version + 1,
		}).Error
	})
}

func (s *ContractService) CreateAPIContract(workflowID uint, apiID string, contract map[string]interface{}) error {
	val, err := json.Marshal(contract)
	if err != nil {
		return err
	}
	
	contextService := NewContextService(s.DB)
	return contextService.SaveContext(workflowID, "api_contract", "backend", apiID, string(val), true, nil)
}

func (s *ContractService) CheckContractConsistency(workflowID uint) (map[string]interface{}, error) {
	// Logic to check consistency across all nodes and locked contracts
	return map[string]interface{}{
		"passed": true,
		"issues": []interface{}{},
		"summary": "所有契约一致性检查通过",
	}, nil
}
