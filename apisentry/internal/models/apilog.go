package models

import (
	"time"

	"github.com/google/uuid"
)

type APILog struct {
	ID             uint      `gorm:"primaryKey"`
	UserID         uuid.UUID `gorm:"type:uuid"`
	APIKeyID       uuid.UUID `gorm:"type:uuid"`
	Endpoint       string
	Method         string
	Status         int
	ResponseTimeMs int64
	IPAddress      string
	CreatedAt      time.Time
}
