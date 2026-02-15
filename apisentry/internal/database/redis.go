package database

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func NewRedis(addr string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	// Test connection
	if err := rdb.Ping(Ctx).Err(); err != nil {
		panic("Failed to connect to Redis: " + err.Error())
	}

	return rdb
}


var Ctx = context.Background()
