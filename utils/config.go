package utils

import (
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration values for the application loaded from environment variables.
type Config struct {
	DBDriver        string        `mapstructure:"DB_DRIVER"`
	DBSource        string        `mapstructure:"DB_SOURCE"`
	CacheSource     string        `mapstructure:"CACHE_SOURCE"`
	ServerAddress   string        `mapstructure:"SERVER_ADDRESS"`
	AccessSecretKey string        `mapstructure:"ACCESS_SECRET_KEY"`
	AccessDuration  time.Duration `mapstructure:"ACCESS_DURATION"`
	ClientOrigin    string        `mapstructure:"CLIENT_ORIGIN"`
}

// LoadConfig reads configuration from an app.env file in the specified path.
func LoadConfig(path string) (config *Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	if err = viper.ReadInConfig(); err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}

// TestConfig returns a default configuration for testing purposes.
func TestConfig() *Config {
	return &Config{
		DBDriver:        "postgres",
		DBSource:        "postgresql://root:secret@localhost:5432/timesense?sslmode=disable",
		CacheSource:     "localhost:6379",
		ServerAddress:   "0.0.0.0:8080",
		AccessSecretKey: "12345678901234567890123456789012",
		AccessDuration:  time.Hour,
		ClientOrigin:    "http://localhost:3000",
	}
}
