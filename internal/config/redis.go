package config

import (
	"context"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client
var Ctx = context.Background()

func ConnectRedis() {
	host := os.Getenv("REDIS_HOST")
	password := os.Getenv("REDIS_PASSWORD")

	client := redis.NewClient(&redis.Options{
		Addr:     host,
		Password: password,
		DB:       0,
	})

	_, err := client.Ping(Ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis. \n", err)
	}

	log.Println("Redis Connected")
	RedisClient = client
}
