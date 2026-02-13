package config

import (
	"context"
	"log"
	"os"
	"strings"
	"time"
)

type Config struct {
	Port          string
	MongoURI      string
	MongoDB       string
	RabbitURL     string
	RabbitQueue   string
	PublicKeyPath string
}

func (c Config) Ctx() context.Context {
	ctx, _ := context.WithTimeout(context.Background(), 10*time.Second)
	return ctx
}

func getenv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func maskAmqpURL(u string) string {
	if i := strings.Index(u, "://"); i != -1 {
		rest := u[i+3:]
		if at := strings.Index(rest, "@"); at != -1 {
			return u[:i+3] + "***:***@" + rest[at+1:]
		}
	}
	return u
}

func Load() Config {
	cfg := Config{
		Port:          getenv("PORT", "5000"),
		MongoURI:      getenv("MONGO_URI", "mongodb://mongo:27017"),
		MongoDB:       getenv("MONGO_DB", "efact"),
		RabbitURL:     getenv("RABBIT_URL", "amqp://guest:guest@rabbitmq:5672/"),
		RabbitQueue:   getenv("RABBIT_QUEUE", "documents.created.q"),
		PublicKeyPath: getenv("PUBLIC_KEY_PATH", "./keys/public_key.pem"),
	}

	// Log de verificación (clave para detectar IP vieja)
	log.Printf("config loaded: PORT=%s MONGO_URI=%s MONGO_DB=%s RABBIT_URL=%s RABBIT_QUEUE=%s",
		cfg.Port, cfg.MongoURI, cfg.MongoDB, maskAmqpURL(cfg.RabbitURL), cfg.RabbitQueue)

	return cfg
}
