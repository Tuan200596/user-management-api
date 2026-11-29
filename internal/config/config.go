package config

import (
	"fmt"
	"os"

	"github.com/Tuan200596/user-management-api/internal/utils"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type Config struct {
	ServerAddress      string
	DB                 DatabaseConfig
	MailProviderType   string
	MailProviderConfig map[string]any
}

func NewConfig() *Config {
	mailProviderType := utils.GetEnv("MAIL_PROVIDER_TYPE", "mock")
	mailProviderConfig := make(map[string]any)

	if mailProviderType == "mailtrap" {
		mailProviderConfig["mailtrap"] = map[string]any{
			"mail_sender":      os.Getenv("MAILTRAP_MAIL_SENDER"),
			"name_sender":      os.Getenv("MAILTRAP_NAME_SENDER"),
			"mailtrap_url":     os.Getenv("MAILTRAP_URL"),
			"mailtrap_api_key": os.Getenv("MAILTRAP_API_KEY"),
		}
	}

	return &Config{
		ServerAddress: fmt.Sprintf(
			":%s",
			utils.GetEnv("SERVER_PORT", "8080"),
		),

		DB: DatabaseConfig{
			Host:     utils.GetEnv("DB_HOST", "localhost"),
			Port:     utils.GetEnv("DB_PORT", "5432"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			DBName:   os.Getenv("DB_NAME"),
			SSLMode:  utils.GetEnv("DB_SSLMODE", "disable"),
		},

		MailProviderType:   mailProviderType,
		MailProviderConfig: mailProviderConfig,
	}
}

func (c *Config) DNS() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DB.Host,
		c.DB.Port,
		c.DB.User,
		c.DB.Password,
		c.DB.DBName,
		c.DB.SSLMode,
	)
}
