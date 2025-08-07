package configs

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type Config struct {
	DB     DBConfig
	Server struct {
		Port string
	}
}

func Load() *Config {
	cfg := Config{}
	cfg.DB.Host = "localhost"
	cfg.DB.Port = "5432"
	cfg.DB.User = "postgres"
	cfg.DB.Password = "mysecretpassword"
	cfg.DB.Name = "product_db"
	cfg.Server.Port = "8080"
	return &cfg
}
