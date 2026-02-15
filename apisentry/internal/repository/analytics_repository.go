package repository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AnalyticsRepository struct {
	DB *gorm.DB
}

func NewAnalyticsRepository(db *gorm.DB) *AnalyticsRepository {
	return &AnalyticsRepository{DB: db}
}

func (r *AnalyticsRepository) TotalRequests(userID uuid.UUID) (int64, error) {
	var count int64
	err := r.DB.Model(&struct{ ID int }{}).
		Table("api_logs").
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (r *AnalyticsRepository) RequestsLastHour(userID uuid.UUID) (int64, error) {
	var count int64
	err := r.DB.Table("api_logs").
		Where("user_id = ? AND created_at >= ?", userID, time.Now().Add(-1*time.Hour)).
		Count(&count).Error
	return count, err
}

func (r *AnalyticsRepository) StatusDistribution(userID uuid.UUID) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.DB.Table("api_logs").
		Select("status, COUNT(*) as count").
		Where("user_id = ?", userID).
		Group("status").
		Scan(&results).Error
	return results, err
}

func (r *AnalyticsRepository) TopEndpoints(userID uuid.UUID) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.DB.Table("api_logs").
		Select("endpoint, COUNT(*) as count").
		Where("user_id = ?", userID).
		Group("endpoint").
		Order("count DESC").
		Limit(5).
		Scan(&results).Error
	return results, err
}

func (r *AnalyticsRepository) RequestsPerMinute(userID uuid.UUID) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	err := r.DB.Raw(`
		SELECT 
			TO_CHAR(date_trunc('minute', created_at), 'HH24:MI') as minute,
			COUNT(*) as count
		FROM api_logs
		WHERE user_id = ?
		AND created_at >= NOW() - INTERVAL '60 minutes'
		GROUP BY minute
		ORDER BY minute ASC
	`, userID).Scan(&results).Error

	if results == nil {
		results = []map[string]interface{}{}
	}

	return results, err
}

func (r *AnalyticsRepository) GlobalTotalRequests() (int64, error) {
	var count int64
	err := r.DB.Table("api_logs").Count(&count).Error
	return count, err
}

func (r *AnalyticsRepository) GlobalLastHour() (int64, error) {
	var count int64
	err := r.DB.Table("api_logs").
		Where("created_at >= NOW() - INTERVAL '1 hour'").
		Count(&count).Error
	return count, err
}

func (r *AnalyticsRepository) GlobalStatusDistribution() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.DB.Table("api_logs").
		Select("status, COUNT(*) as count").
		Group("status").
		Scan(&results).Error
	
	if results == nil {
		results = []map[string]interface{}{}
	}	
	return results, err
}

func (r *AnalyticsRepository) TopUsers() ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.DB.Raw(`
		SELECT user_id, COUNT(*) as count
		FROM api_logs
		GROUP BY user_id
		ORDER BY count DESC
		LIMIT 5
	`).Scan(&results).Error

	if results == nil {
		results = []map[string]interface{}{}
	}

	return results, err
}

func (r *AnalyticsRepository) GlobalRequestsPerMinute() ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	err := r.DB.Raw(`
		SELECT 
			TO_CHAR(date_trunc('minute', created_at), 'HH24:MI') as minute,
			COUNT(*) as count
		FROM api_logs
		WHERE created_at >= NOW() - INTERVAL '60 minutes'
		GROUP BY minute
		ORDER BY minute ASC
	`).Scan(&results).Error

	if results == nil {
		results = []map[string]interface{}{}
	}

	return results, err
}
