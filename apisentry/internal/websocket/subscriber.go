package websocket

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
)

func StartSubscriber(rdb *redis.Client, hub *Hub) {

	ctx := context.Background()

	go func() {

		pubsub := rdb.Subscribe(ctx, "live_events")

		ch := pubsub.Channel()

		for msg := range ch {
			log.Println("Redis Event:", msg.Payload)
			hub.Broadcast([]byte(msg.Payload))
		}
	}()
}
