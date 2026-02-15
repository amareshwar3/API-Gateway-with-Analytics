package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/amareshwar3/apisentry/internal/models"
	"gorm.io/gorm"
)

func LoggingMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		start := time.Now()

		c.Next()

		duration := time.Since(start)

		userIDStr := c.GetString("user_id")
		apiKeyIDStr := c.GetString("api_key_id")

		userID, _ := uuid.Parse(userIDStr)
		apiKeyID, _ := uuid.Parse(apiKeyIDStr)

		log := models.APILog{
			UserID:         userID,
			APIKeyID:       apiKeyID,
			Endpoint:       c.FullPath(),
			Method:         c.Request.Method,
			Status:         c.Writer.Status(),
			ResponseTimeMs: duration.Milliseconds(),
			IPAddress:      c.ClientIP(),
		}

		db.Create(&log)
	}
}
