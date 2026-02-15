package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/golang-jwt/jwt/v5"

	"github.com/amareshwar3/apisentry/internal/models"
	"github.com/amareshwar3/apisentry/internal/repository"
	"github.com/amareshwar3/apisentry/internal/utils"
)

type AuthService struct {
	UserRepo *repository.UserRepository
	JWTSecret string
}

func NewAuthService(repo *repository.UserRepository, secret string) *AuthService {
	return &AuthService{
		UserRepo: repo,
		JWTSecret: secret,
	}
}

func (s *AuthService) Register(email, password string, role models.Role) error {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return err
	}

	user := &models.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		IsActive:     true,
	}

	return s.UserRepo.Create(user)
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.UserRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !utils.CheckPassword(user.PasswordHash, password) {
		return "", errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID.String(),
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour).Unix(),
	})

	return token.SignedString([]byte(s.JWTSecret))
}
