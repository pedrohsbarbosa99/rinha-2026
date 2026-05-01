package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port int
}

func Load() Config {
	return Config{
		Port: envInt("PORT", 3000),
	}
}

func envInt(name string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(name))
	if err != nil {
		return fallback
	}
	return value
}
