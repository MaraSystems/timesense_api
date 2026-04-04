package utils

type Config struct {
	Port        string `json:"port"`
	DatabaseURL string `json:"database_url"`
	DBDriver    string `json:"db_driver"`
}

func LoadConfig() (*Config, error) {
	// For simplicity, we will hardcode the configuration values here.
	// In a real application, you might want to load these from a file or environment variables.

	return &Config{
		Port:        "8080",
		DatabaseURL: "postgres://root:secret@localhost:5432/timesense",
		DBDriver:    "pgx",
	}, nil
}
