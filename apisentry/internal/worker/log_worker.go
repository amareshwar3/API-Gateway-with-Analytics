package worker

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"gorm.io/gorm"
	"github.com/redis/go-redis/v9"

	"github.com/amareshwar3/apisentry/internal/models"
)

type LogWorker struct {
	DB  *gorm.DB
	RDB *redis.Client
	Ctx context.Context
}

func NewLogWorker(db *gorm.DB, rdb *redis.Client) *LogWorker {
	return &LogWorker{
		DB:  db,
		RDB: rdb,
		Ctx: context.Background(),
	}
}

func (w *LogWorker) ProcessLog(entry *models.APILog) {

	// 1️⃣ Save to database
	if err := w.DB.Create(entry).Error; err != nil {
		log.Println("Failed to save log:", err)
		return
	}

	// 2️⃣ Publish event to Redis
	eventPayload, err := json.Marshal(map[string]interface{}{
		"type":     "new_log",
		"endpoint": entry.Endpoint,
		"status":   entry.Status,
		"time":     time.Now(),
	})

	if err != nil {
		log.Println("Failed to marshal event:", err)
		return
	}

	err = w.RDB.Publish(w.Ctx, "live_events", eventPayload).Err()
	if err != nil {
		log.Println("Failed to publish event:", err)
	}
}
