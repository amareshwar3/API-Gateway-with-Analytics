package repository

import (
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/amareshwar3/apisentry/internal/models"
)

type APIKeyRepository struct {
	DB *gorm.DB
}

func NewAPIKeyRepository(db *gorm.DB) *APIKeyRepository {
	return &APIKeyRepository{DB: db}
}

func (r *APIKeyRepository) Create(key *models.APIKey) error {
	return r.DB.Create(key).Error
}

func (r *APIKeyRepository) FindByKey(key string) (*models.APIKey, error) {
	var apiKey models.APIKey
	err := r.DB.Where("key = ? AND is_active = true", key).First(&apiKey).Error
	return &apiKey, err
}

func (r *APIKeyRepository) FindByUser(userID uuid.UUID) ([]models.APIKey, error) {
	var keys []models.APIKey
	err := r.DB.Where("user_id = ?", userID).Find(&keys).Error
	return keys, err
}

func (r *APIKeyRepository) Delete(id uuid.UUID) error {
	return r.DB.Delete(&models.APIKey{}, "id = ?", id).Error
}

func (r *APIKeyRepository) UpdateRateLimit(id uuid.UUID, rate int) error {
	return r.DB.Model(&models.APIKey{}).
		Where("id = ?", id).
		Update("rate_limit", rate).Error
}
