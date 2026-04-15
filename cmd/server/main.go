package main

import (
	"log"

	"github.com/txpulse219-commits/go-blog-api/configs"
	"github.com/txpulse219-commits/go-blog-api/pkg/cache"
	"github.com/txpulse219-commits/go-blog-api/pkg/database"
	"github.com/txpulse219-commits/go-blog-api/pkg/queue"
	"github.com/txpulse219-commits/go-blog-api/internal/routes"
)

func main() {

	cfg := configs.Load()

	database.Connect(cfg.DBUrl)
	cache.Connect(cfg.RedisAddr)
	queue.Connect(cfg.RabbitURL)

	r := routes.Setup(cfg.JWTSecret)

	log.Println("Server started at", cfg.AppPort)

	r.Run(":" + cfg.AppPort)
}