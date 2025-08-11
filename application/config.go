package application

import (
	"os"
	"strconv"
)

type Config struct {
	RedisAddress string
	ServerPort   uint16
}

func LoadConfig() Config {
	cfg := Config{
		RedisAddress: "localhost:6379",
		ServerPort:   3000,
	}

	if redisAddr, exists := os.LookupEnv("REDIS_ADDR"); exists {
		cfg.RedisAddress = redisAddr
	}

	if port, exists := os.LookupEnv("SERVER_PORT"); exists {
		if p, err := strconv.ParseUint(port, 10, 16); err == nil {
			cfg.ServerPort = uint16(p)
		}
	}

	return cfg
}
