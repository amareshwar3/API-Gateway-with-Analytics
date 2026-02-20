// package middleware

// import (
// 	"net/http"
// 	"strconv"
// 	"time"

// 	"github.com/gin-gonic/gin"
// 	"github.com/redis/go-redis/v9"

// 	"github.com/amareshwar3/apisentry/internal/database"
// )

// func RateLimitMiddleware(rdb *redis.Client) gin.HandlerFunc {
// 	return func(c *gin.Context) {

// 		apiKeyID := c.GetString("api_key_id")
// 		rateLimit := c.GetInt("rate_limit")

// 		window := int64(60) // 60 seconds window
// 		now := time.Now().Unix()
// 		windowStart := now - window

// 		key := "rate:" + apiKeyID

// 		// Remove old entries
// 		rdb.ZRemRangeByScore(database.Ctx, key, "0", strconv.FormatInt(windowStart, 10))

// 		// Count current requests in window
// 		count, err := rdb.ZCard(database.Ctx, key).Result()
// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit error"})
// 			c.Abort()
// 			return
// 		}

// 		if int(count) >= rateLimit {
// 			c.JSON(http.StatusTooManyRequests, gin.H{
// 				"error": "rate limit exceeded (sliding window)",
// 			})
// 			c.Abort()
// 			return
// 		}

// 		// Add current request
// 		member := strconv.FormatInt(now, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10)

// 		err = rdb.ZAdd(database.Ctx, key, redis.Z{
// 			Score:  float64(now),
// 			Member: member,
// 		}).Err()

// 		if err != nil {
// 			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit add error"})
// 			c.Abort()
// 			return
// 		}

// 		// Set expiry to avoid memory leak
// 		rdb.Expire(database.Ctx, key, time.Duration(window)*time.Second)

// 		c.Next()
// 	}
// }






package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var rateLimitScript = redis.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local windowStart = now - window

-- Remove old entries
redis.call("ZREMRANGEBYSCORE", key, 0, windowStart)

-- Count current window
local current = redis.call("ZCARD", key)

if current >= limit then
    return {0, current}
end

-- Add new request
redis.call("ZADD", key, now, now .. "-" .. math.random())

-- Set expiry
redis.call("EXPIRE", key, window)

return {1, current + 1}
`)

func RateLimitMiddleware(rdb *redis.Client) gin.HandlerFunc {

	ctx := context.Background()

	return func(c *gin.Context) {

		apiKeyID := c.GetString("api_key_id")
		rateLimit := c.GetInt("rate_limit")

		window := int64(60)
		now := time.Now().Unix()

		key := "rate:" + apiKeyID

		result, err := rateLimitScript.Run(ctx, rdb, []string{key},
			now,
			window,
			rateLimit,
		).Result()

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit error"})
			c.Abort()
			return
		}

		res := result.([]interface{})

		allowed := res[0].(int64)
		currentCount := res[1].(int64)

		remaining := rateLimit - int(currentCount)
		if remaining < 0 {
			remaining = 0
		}

		// Set headers
		c.Header("X-RateLimit-Limit", strconv.Itoa(rateLimit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Window", strconv.FormatInt(window, 10))

		if allowed == 0 {

			retryAfter := 60
			c.Header("Retry-After", strconv.Itoa(retryAfter))

			// Track blocked metric
			rdb.Incr(ctx, "metrics:blocked:"+apiKeyID)

			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded (sliding window)",
			})
			c.Abort()
			return
		}

		// Track success metric
		rdb.Incr(ctx, "metrics:success:"+apiKeyID)

		c.Next()
	}
}
