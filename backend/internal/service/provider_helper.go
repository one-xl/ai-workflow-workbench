package service

import "ai-workflow-workbench/backend/internal/model"

func (s *Service) ProviderForHandler(userID uint, id uint) (model.ModelProvider, string, error) {
	return s.providerWithKey(userID, id)
}
