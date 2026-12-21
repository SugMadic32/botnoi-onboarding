package datasources

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)

type RedisConnection struct {
	Context   context.Context
	RedisWR   *redis.Client
	RedisRead *redis.Client
}

func NewRedisConnection() *RedisConnection {

	opt, err := redis.ParseURL(os.Getenv("REDIS_URI"))
	if err != nil {
		panic("REDIS_URI problem: " + err.Error())
	}
	rdb := redis.NewClient(opt)

	optRead, err := redis.ParseURL(os.Getenv("REDISREAD_URI"))
	if err != nil {
		panic("REDISREAD_URI problem: " + err.Error())
	}
	rdbRead := redis.NewClient(optRead)

	return &RedisConnection{
		Context: context.Background(),

		RedisWR:   rdb,
		RedisRead: rdbRead,
	}
}
