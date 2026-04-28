package config

type Config struct {
	DBConfig     DBConfig
	JWTSecretKey string
}

type DBConfig struct {
	Driver string
	Path   string
}

func LoadConfig() *Config {
	return &Config{
		DBConfig: DBConfig{
			Driver: "sqlite",
			Path:   "test.db",
		},
		JWTSecretKey: "your-secret-key",
	}
}
