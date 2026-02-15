package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/amareshwar3/apisentry/internal/repository"
)

func APIKeyMiddleware(repo *repository.APIKeyRepository) gin.HandlerFunc {
	return func(c *gin.Context) {

		key := c.GetHeader("X-API-KEY")
		if key == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing api key"})
			c.Abort()
			return
		}

		apiKey, err := repo.FindByKey(key)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid api key"})
			c.Abort()
			return
		}

		c.Set("user_id", apiKey.UserID.String())
		c.Set("api_key_id", apiKey.ID.String())
		c.Set("rate_limit", apiKey.RateLimit)

		c.Next()
	}
}
