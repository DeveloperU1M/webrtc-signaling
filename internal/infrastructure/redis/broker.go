package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisBroker struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisBroker(addr, password string, db int) (*RedisBroker, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx := context.Background()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisBroker{
		client: rdb,
		ctx:    ctx,
	}, nil
}

// IMPLEMENTACIÓN 1
func (r *RedisBroker) Publish(roomID string, message []byte) error {
	channel := "room:" + roomID
	return r.client.Publish(r.ctx, channel, message).Err()
}

// IMPLEMENTACIÓN 2
func (r *RedisBroker) Subscribe(roomID string, handler func([]byte)) error {
	channel := "room:" + roomID
	pubsub := r.client.Subscribe(r.ctx, channel)

	_, err := pubsub.Receive(r.ctx)
	if err != nil {
		return err
	}

	go func() {
		ch := pubsub.Channel()
		for msg := range ch {
			handler([]byte(msg.Payload))
		}
	}()

	return nil
}