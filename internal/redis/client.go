package redis

import (
	"context"

	"github.com/go-redis/redis/v8"
)

var Client *redis.Client

func Init(addr string) {
	Client = redis.NewClient(&redis.Options{
		Addr: addr,
	})
	if err := Client.Ping(context.Background()).Err(); err != nil {
		panic("failed to connect to Redis: " + err.Error())
	}
}
