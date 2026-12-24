package config

import "os"

// Config contains settings that can be changed without editing the source.
type Config struct {
	Address      string
	DatabasePath string
}

// Load reads server settings from the environment and applies local defaults.
func Load() Config {
	address := os.Getenv("SERVER_ADDRESS")
	if address == "" {
		address = "127.0.0.1:8080"
	}

	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "test.db"
	}

	return Config{Address: address, DatabasePath: databasePath}
}
