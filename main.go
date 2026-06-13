package main

import (
	"log"
	"os"
	"os/signal"
	"raven-backend/handler"
	"raven-backend/server"
	"raven-backend/services/db"
	"raven-backend/services/redisx"
	"raven-backend/services/rss"
	"syscall"

	"raven-backend/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	redisClient, err := redisx.New(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer redisClient.Close()

	database, err := db.New(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	rssHandler := rss.NewRssHandler(redisClient.Client)

	h := handler.NewHandler(database, rssHandler)

	srv := server.NewServer(cfg, h)

	go func() {
		if err := srv.Router.Run(":" + cfg.Port); err != nil {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("done")
}
