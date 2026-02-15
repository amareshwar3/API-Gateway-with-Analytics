package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"github.com/amareshwar3/apisentry/internal/database"
)

func RateLimitMiddleware(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {

		apiKeyID := c.GetString("api_key_id")
		rateLimit := c.GetInt("rate_limit")

		key := "rate:" + apiKeyID

		val, err := rdb.Get(database.Ctx, key).Result()

		if err == redis.Nil {
			// First request in window
			err = rdb.Set(database.Ctx, key, rateLimit-1, time.Minute).Err()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit error"})
				c.Abort()
				return
			}
			c.Next()
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "redis error"})
			c.Abort()
			return
		}

		current, _ := strconv.Atoi(val)

		if current <= 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		err = rdb.Decr(database.Ctx, key).Err()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit decrement error"})
			c.Abort()
			return
		}

		c.Next()
	}
}
