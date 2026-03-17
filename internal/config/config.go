package config

import "os"

type Config struct {
	BotToken    string
	DatabaseURL string
}

func Load() *Config {
	return &Config{
		BotToken:    os.Getenv("BOT_TOKEN"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
}
