package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"efact/ms2/internal/config"
	"efact/ms2/internal/db"
	"efact/ms2/internal/processor"
	"efact/ms2/internal/queue"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-sig; log.Printf("MS2 shutting down..."); cancel() }()

	mongoClient, err := db.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatalf("MS2 mongo connect error: %v", err)
	}
	defer mongoClient.Disconnect(ctx)

	repo := db.NewDocumentsRepository(mongoClient, cfg.MongoDB)

	proc, err := processor.NewProcessor(cfg.PrivateKeyPath, repo)
	if err != nil {
		log.Fatalf("MS2 processor init error: %v", err)
	}

	c := queue.NewConsumer(cfg.RabbitURL, cfg.RabbitQueue)
	defer c.Close()

	log.Printf("MS2 starting...")
	if err := c.Start(ctx, proc); err != nil && err != context.Canceled {
		log.Fatalf("MS2 stopped: %v", err)
	}
}
