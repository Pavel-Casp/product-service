// Package configs содержит конфигурацию приложения
package configs

// Config represents the main application configuration structure.
type Config struct {
	DB     DBConfig
	Server ServerConfig
}

// DBConfig contains database connection parameters.
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// ServerConfig contains HTTP server configuration.
type ServerConfig struct {
	Port string
}

// Load initializes and returns the application configuration.
func Load() *Config {
	cfg := Config{
		DB: DBConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "postgres",
			Password: "mysecretpassword",
			Name:     "product_db",
		},
		Server: ServerConfig{
			Port: "8080",
		},
	}
	return &cfg
}
