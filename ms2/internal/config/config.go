package config

import (
	"log"
	"os"
	"strings"
)

type Config struct {
	MongoURI       string
	MongoDB        string
	RabbitURL      string
	RabbitQueue    string
	PrivateKeyPath string
}

func getenv(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	return v
}

func mask(u string) string {
	i := strings.Index(u, "://")
	if i == -1 {
		return u
	}
	rest := u[i+3:]
	at := strings.Index(rest, "@")
	if at == -1 {
		return u
	}
	return u[:i+3] + "***:***@" + rest[at+1:]
}

func Load() Config {
	cfg := Config{
		MongoURI:       getenv("MONGO_URI", "mongodb://mongo:27017"),
		MongoDB:        getenv("MONGO_DB", "efact"),
		RabbitURL:      getenv("RABBIT_URL", "amqp://guest:guest@rabbitmq:5672/"),
		RabbitQueue:    getenv("RABBIT_QUEUE", "documents.created.q"),
		PrivateKeyPath: getenv("PRIVATE_KEY_PATH", "/keys/private_key.pem"),
	}

	log.Printf("MS2 config: MONGO_URI=%s MONGO_DB=%s RABBIT_URL=%s RABBIT_QUEUE=%s PRIVATE_KEY_PATH=%s",
		cfg.MongoURI, cfg.MongoDB, mask(cfg.RabbitURL), cfg.RabbitQueue, cfg.PrivateKeyPath)

	return cfg
}
