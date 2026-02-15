package services

import (
	"github.com/google/uuid"
	"github.com/amareshwar3/apisentry/internal/models"
	"github.com/amareshwar3/apisentry/internal/repository"
	"github.com/amareshwar3/apisentry/internal/utils"
	"errors"
)

type APIKeyService struct {
	Repo *repository.APIKeyRepository
}

func NewAPIKeyService(repo *repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{Repo: repo}
}

func (s *APIKeyService) Create(userID uuid.UUID) (*models.APIKey, error) {

	keyValue, err := utils.GenerateAPIKey()
	if err != nil {
		return nil, err
	}

	apiKey := &models.APIKey{
		ID:        uuid.New(),
		UserID:    userID,
		Key:       keyValue,
		RateLimit: 100,
		IsActive:  true,
	}

	err = s.Repo.Create(apiKey)
	if err != nil {
		return nil, err
	}

	return apiKey, nil
}

func (s *APIKeyService) UpdateRateLimit(id uuid.UUID, newLimit int, role string) error {

	if newLimit < 10 {
		return errors.New("rate limit too low")
	}

	if role == "USER" && newLimit > 1000 {
		return errors.New("user cannot exceed 1000")
	}

	if role == "ADMIN" && newLimit > 10000 {
		return errors.New("admin limit exceeded")
	}

	return s.Repo.UpdateRateLimit(id, newLimit)
}
