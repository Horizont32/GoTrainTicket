package config

import (
	"log"
	"os"

	envs "github.com/joho/godotenv"
)

type Settings struct {
	TG_BOT_TOKEN string

	REDIS_HOST string
	REDIS_PORT int
	REDIS_DB   int
	REDIS_USER string
	REDIS_PWD  string
}

func LoadSettings() *Settings {
	if err := envs.Load(); err != nil {
		log.Fatal(err)
	}

	settings := &Settings{
		TG_BOT_TOKEN: os.Getenv("BOT_TOKEN"),
	}

	return settings
}
