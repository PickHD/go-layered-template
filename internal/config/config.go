package config

import (
	"fmt"
	"os"
)

type Config struct {
	ServerConfig   *ServerConfig
	DatabaseConfig *DatabaseConfig
}

type ServerConfig struct {
	ID   string
	Env  string
	Name string
	Port int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	Name     string
	SslMode  string
}

func NewConfiguration() *Config {
	return &Config{
		&ServerConfig{
			ID:   getEnv("APP_ID", "id"),
			Env:  getEnv("APP_ENV", "development"),
			Name: getEnv("APP_NAME", "go-layered-template"),
			Port: getEnvInt("APP_PORT", 8080),
		},
		&DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			Username: getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "jk12h3lkjjdba"),
			Name:     getEnv("DB_NAME", "test"),
			SslMode:  getEnv("DB_SSLMODE", "disable"),
		},
	}
}

func (d *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		d.Host, d.Port, d.Username, d.Password, d.Name, d.SslMode)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue := parseInt(value); intValue != 0 {
			return intValue
		}
	}
	return defaultValue
}

func parseInt(s string) int {
	var result int
	for _, char := range s {
		if char >= '0' && char <= '9' {
			result = result*10 + int(char-'0')
		} else {
			return 0
		}
	}
	return result
}
