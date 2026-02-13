package main

import (
	"log"
	"net/http"
	"time"

	"efact/ms1/internal/config"
	"efact/ms1/internal/crypto"
	"efact/ms1/internal/db"
	dochttp "efact/ms1/internal/http"
	"efact/ms1/internal/queue"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.Load()

	mongoClient, err := db.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatalf("mongo connect error: %v", err)
	}
	defer func() { _ = mongoClient.Disconnect(cfg.Ctx()) }()

	repo := db.NewDocumentsRepository(mongoClient, cfg.MongoDB)

	pub, err := queue.NewRabbitPublisher(cfg.RabbitURL, cfg.RabbitQueue)
	if err != nil {
		log.Fatalf("rabbit publisher init error (after retries): %v", err)
	}
	defer pub.Close()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))

	pubKey, err := crypto.LoadPublicKey(cfg.PublicKeyPath)
	if err != nil {
		log.Fatalf("public key load error: %v", err)
	}

	h := dochttp.NewHandler(repo, pub, pubKey)
	h.RegisterRoutes(r)

	addr := ":" + cfg.Port
	log.Printf("MS1 listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
