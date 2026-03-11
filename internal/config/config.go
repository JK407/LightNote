package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPPort    int
	DBPath      string
	JWTSecret   string
	AllowSignup bool
	DataDir     string
}

func Load() *Config {
	port := 8080
	if p := os.Getenv("HTTP_PORT"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			port = v
		}
	}
	dbPath := "data/lightnote.db"
	if p := os.Getenv("DB_PATH"); p != "" {
		dbPath = p
	}
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}
	allowSignup := true
	if v := os.Getenv("ALLOW_SIGNUP"); v == "false" || v == "0" {
		allowSignup = false
	}
	dataDir := "data"
	if d := os.Getenv("DATA_DIR"); d != "" {
		dataDir = d
	}
	return &Config{
		HTTPPort:    port,
		DBPath:      dbPath,
		JWTSecret:   jwtSecret,
		AllowSignup: allowSignup,
		DataDir:     dataDir,
	}
}
