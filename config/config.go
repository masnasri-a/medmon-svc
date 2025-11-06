package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port string
		Host string
		Env  string
	}
	Database struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
		SSLMode  string
	}
	Elasticsearch struct {
		Addresses   []string
		Username    string
		Password    string
		IndexPrefix string
	}
	JWT struct {
		Secret        string
		AccessExpiry  string
		RefreshExpiry string
	}
	Log struct {
		Level string
	}
}

var AppConfig *Config

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		// Try to load from .env.example if .env doesn't exist
		if _, err := os.Stat(".env"); os.IsNotExist(err) {
			log.Println("Warning: .env file not found, using environment variables")
		}
	}

	config := &Config{}

	// Server config
	config.Server.Port = getEnv("SERVER_PORT", "8080")
	config.Server.Host = getEnv("SERVER_HOST", "0.0.0.0")
	config.Server.Env = getEnv("ENV", "development")

	// Database config
	config.Database.Host = getEnv("DB_HOST", "localhost")
	config.Database.Port = getEnv("DB_PORT", "5432")
	config.Database.User = getEnv("DB_USER", "postgres")
	config.Database.Password = getEnv("DB_PASSWORD", "postgres")
	config.Database.Name = getEnv("DB_NAME", "medmon")
	config.Database.SSLMode = getEnv("DB_SSLMODE", "disable")

	// Elasticsearch config
	esAddress := getEnv("ES_ADDRESSES", "http://localhost:9200")
	config.Elasticsearch.Addresses = []string{esAddress}
	config.Elasticsearch.Username = getEnv("ES_USERNAME", "elastic")
	config.Elasticsearch.Password = getEnv("ES_PASSWORD", "changeme")
	config.Elasticsearch.IndexPrefix = getEnv("ES_INDEX_PREFIX", "online-news")

	// JWT config
	config.JWT.Secret = getEnv("JWT_SECRET", "your-secret-key-change-this")
	config.JWT.AccessExpiry = getEnv("JWT_ACCESS_EXPIRY", "15m")
	config.JWT.RefreshExpiry = getEnv("JWT_REFRESH_EXPIRY", "7d")

	// Log config
	config.Log.Level = getEnv("LOG_LEVEL", "info")

	AppConfig = config
	return config
}

func getEnv(key, defaultValue string) string {
	if value := viper.GetString(key); value != "" {
		return value
	}
	return defaultValue
}
