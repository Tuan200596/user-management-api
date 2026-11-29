package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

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
	mailProviderType := utils.GetEnv(
		"MAIL_PROVIDER_TYPE",
		"mock",
	)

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
		ServerAddress: ":" + utils.GetEnv(
			"SERVER_PORT",
			"8080",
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

// ValidateAPI checks configuration required by the API.
func (c *Config) ValidateAPI() error {
	if err := validateEnvironment(); err != nil {
		return err
	}

	_, port, err := net.SplitHostPort(c.ServerAddress)
	if err != nil {
		return fmt.Errorf("invalid SERVER_PORT")
	}

	if err := validatePort("SERVER_PORT", port); err != nil {
		return err
	}

	if err := c.DB.Validate(); err != nil {
		return err
	}

	requiredKeys := []string{
		"API_KEY",
		"JWT_SECRET",
		"JWT_ENCRYPT_KEY",
		"RABBITMQ_URL",
	}

	if err := validateRequiredEnv(requiredKeys...); err != nil {
		return err
	}

	if err := validateIntegerEnv(
		"REDIS_DB", 0,
	); err != nil {
		return err
	}

	if err := validateIntegerEnv(
		"RATE_LIMITER_REQUEST_SEC", 1,
	); err != nil {
		return err
	}

	if err := validateIntegerEnv(
		"RATE_LIMITER_REQUEST_BURST", 1,
	); err != nil {
		return err
	}

	if err := validateIntegerEnv(
		"LIMIT_ITEM_ON_PER_PAGE", 1,
	); err != nil {
		return err
	}

	return c.validateMailProvider()
}

// ValidateWorker checks configuration required by the worker.
func (c *Config) ValidateWorker() error {
	if err := validateEnvironment(); err != nil {
		return err
	}

	if err := validateRequiredEnv(
		"RABBITMQ_URL",
	); err != nil {
		return err
	}

	return c.validateMailProvider()
}

// Validate checks database connection settings.
func (c DatabaseConfig) Validate() error {
	requiredFields := []struct {
		name  string
		value string
	}{
		{"DB_HOST", c.Host},
		{"DB_USER", c.User},
		{"DB_PASSWORD", c.Password},
		{"DB_NAME", c.DBName},
	}

	for _, field := range requiredFields {
		if strings.TrimSpace(field.value) == "" {
			return fmt.Errorf(
				"%s is required",
				field.name,
			)
		}
	}

	if err := validatePort(
		"DB_PORT",
		c.Port,
	); err != nil {
		return err
	}

	switch c.SSLMode {
	case "disable",
		"allow",
		"prefer",
		"require",
		"verify-ca",
		"verify-full":
		return nil

	default:
		return fmt.Errorf("invalid DB_SSLMODE")
	}
}

// DSN builds a PostgreSQL connection URL with escaped credentials.
func (c *Config) DSN() string {
	connectionURL := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			c.DB.User,
			c.DB.Password,
		),
		Host: net.JoinHostPort(
			c.DB.Host,
			c.DB.Port,
		),
		Path: "/" + c.DB.DBName,
	}

	query := connectionURL.Query()
	query.Set("sslmode", c.DB.SSLMode)

	connectionURL.RawQuery = query.Encode()

	return connectionURL.String()
}

// DNS preserves compatibility with existing callers.
// Deprecated: use DSN instead.
func (c *Config) DNS() string {
	return c.DSN()
}

func (c *Config) validateMailProvider() error {
	switch c.MailProviderType {
	case "mock":
		return nil

	case "mailtrap":
		return validateRequiredEnv(
			"MAILTRAP_API_KEY",
			"MAILTRAP_URL",
			"MAILTRAP_MAIL_SENDER",
			"MAILTRAP_NAME_SENDER",
		)

	default:
		return fmt.Errorf("unsupported MAIL_PROVIDER_TYPE")
	}
}

func validateEnvironment() error {
	switch utils.GetEnv("APP_ENV", "development") {
	case "development", "production", "test", "perf":
		return nil

	default:
		return fmt.Errorf("invalid APP_ENV")
	}
}

func validateRequiredEnv(keys ...string) error {
	for _, key := range keys {
		if strings.TrimSpace(os.Getenv(key)) == "" {
			return fmt.Errorf("%s is required", key)
		}
	}

	return nil
}

func validatePort(key, value string) error {
	port, err := strconv.Atoi(value)

	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf(
			"%s must be a valid port number",
			key,
		)
	}

	return nil
}

func validateIntegerEnv(key string, minimum int) error {
	value := os.Getenv(key)

	if value == "" {
		return nil
	}

	number, err := strconv.Atoi(value)

	if err != nil || number < minimum {
		return fmt.Errorf(
			"%s must be an integer greater than or equal to %d",
			key,
			minimum,
		)
	}

	return nil
}
