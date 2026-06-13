package config

func Load() *Config {
	return &Config{
		AppPort: getEnv("APP_PORT", "8081"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USERNAME", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "root"),
		DBName:     getEnv("DB_NAME", "order_service"),

		SSLMode: getEnv("SSL_MODE", "disable"),

		GINMode: getEnv("GIN_MODE", "debug"),
	}
}
