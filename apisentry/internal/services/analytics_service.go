package services

import (
	"github.com/google/uuid"

	"github.com/amareshwar3/apisentry/internal/repository"
)

type AnalyticsService struct {
	Repo *repository.AnalyticsRepository
}

func NewAnalyticsService(repo *repository.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{Repo: repo}
}

func (s *AnalyticsService) GetUserSummary(userID uuid.UUID) (map[string]interface{}, error) {

	total, err := s.Repo.TotalRequests(userID)
	if err != nil {
		return nil, err
	}

	lastHour, err := s.Repo.RequestsLastHour(userID)
	if err != nil {
		return nil, err
	}

	statusDist, err := s.Repo.StatusDistribution(userID)
	if err != nil {
		return nil, err
	}

	topEndpoints, err := s.Repo.TopEndpoints(userID)
	if err != nil {
		return nil, err
	}

	rpm, err := s.Repo.RequestsPerMinute(userID)
	if err != nil {
		return nil, err
	}


	return map[string]interface{}{
		"total_requests":      total,
		"last_hour_requests":  lastHour,
		"status_distribution": statusDist,
		"top_endpoints":       topEndpoints,
		"requests_per_minute": rpm,
	}, nil
}


func (s *AnalyticsService) GetGlobalSummary() (map[string]interface{}, error) {

	total, err := s.Repo.GlobalTotalRequests()
	if err != nil {
		return nil, err
	}

	lastHour, err := s.Repo.GlobalLastHour()
	if err != nil {
		return nil, err
	}

	statusDist, err := s.Repo.GlobalStatusDistribution()
	if err != nil {
		return nil, err
	}

	topUsers, err := s.Repo.TopUsers()
	if err != nil {
		return nil, err
	}

	rpm, err := s.Repo.GlobalRequestsPerMinute()
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_requests":      total,
		"last_hour_requests":  lastHour,
		"status_distribution": statusDist,
		"top_users":           topUsers,
		"requests_per_minute": rpm,
	}, nil
}
