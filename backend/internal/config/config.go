package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	OpenAIKey        string
	OpenAIModel      string
	OpenAIEmbedModel string
	AuthToken        string

	PostgresUser string
	PostgresPass string
	PostgresDB   string
	PostgresHost string
	PostgresPort string

	RedisHost string
	RedisPort string

	BackendPort string
	LogLevel    string
}

func Load() *Config {
	_ = godotenv.Load()

	c := &Config{
		OpenAIKey:        getenv("OPENAI_API_KEY", ""),
		OpenAIModel:      getenv("OPENAI_MODEL", "gpt-5.4"),
		OpenAIEmbedModel: getenv("OPENAI_EMBED_MODEL", "text-embedding-3-small"),
		AuthToken:        getenv("APP_AUTH_TOKEN", ""),

		PostgresUser: getenv("POSTGRES_USER", "jd"),
		PostgresPass: getenv("POSTGRES_PASSWORD", "jd"),
		PostgresDB:   getenv("POSTGRES_DB", "jd_scanner"),
		PostgresHost: getenv("POSTGRES_HOST", "localhost"),
		PostgresPort: getenv("POSTGRES_PORT", "5432"),

		RedisHost: getenv("REDIS_HOST", "localhost"),
		RedisPort: getenv("REDIS_PORT", "6379"),

		BackendPort: getenv("BACKEND_PORT", "8080"),
		LogLevel:    getenv("LOG_LEVEL", "info"),
	}

	if c.OpenAIKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}
	if c.AuthToken == "" {
		log.Fatal("APP_AUTH_TOKEN is required")
	}
	return c
}

func (c *Config) PostgresDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.PostgresHost, c.PostgresPort, c.PostgresUser, c.PostgresPass, c.PostgresDB,
	)
}

func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%s", c.RedisHost, c.RedisPort)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
