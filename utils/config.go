package utils

type Config struct {
	ServerPort string `mapstructure:"SERVER_PORT"`
	DBSource   string `mapstructure:"DB_SOURCE"`
	DBDriver   string `mapstructure:"DB_DRIVER"`
}

func LoadConfig() (*Config, error) {
	// For simplicity, we will hardcode the configuration values here.
	// In a real application, you might want to load these from a file or environment variables.

	return &Config{
		ServerPort: "8080",
		DBSource:   "postgres://root:secret@localhost:5432/timesense",
		DBDriver:   "pgx",
	}, nil
}
