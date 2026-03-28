package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	ServerPort int
	ServerHost string

	APIKeys map[string]bool

	Env string
}

func Load() *Config {
	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getInt("DB_PORT", 5432),
		DBUser:     getEnv("DB_USER", "mac_admin"),
		DBPassword: getEnv("DB_PASSWORD", "mac_dev_2026"),
		DBName:     getEnv("DB_NAME", "mac_manager"),

		ServerPort: getInt("SERVER_PORT", 8080),
		ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),

		Env: getEnv("ENV", "development"),
	}

	// 加载 API Keys
	apiKeysStr := getEnv("API_KEYS", "mac_dev_key_2026")
	cfg.APIKeys = make(map[string]bool)
	for _, key := range strings.Split(apiKeysStr, ",") {
		key = strings.TrimSpace(key)
		if key != "" {
			cfg.APIKeys[key] = true
		}
	}

	return cfg
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}
