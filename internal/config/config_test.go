package config

import (
	"net/url"
	"strings"
	"testing"
)

func validDatabaseConfig() DatabaseConfig {
	return DatabaseConfig{
		Host:     "localhost",
		Port:     "5432",
		User:     "test_user",
		Password: "test_password",
		DBName:   "test_database",
		SSLMode:  "disable",
	}
}

func TestDatabaseConfigValidate(t *testing.T) {
	cfg := validDatabaseConfig()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDatabaseConfigMissingPassword(t *testing.T) {
	cfg := validDatabaseConfig()
	cfg.Password = ""

	err := cfg.Validate()

	if err == nil {
		t.Fatal("expected validation error")
	}

	if !strings.Contains(err.Error(), "DB_PASSWORD") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDatabaseConfigInvalidPort(t *testing.T) {
	cfg := validDatabaseConfig()
	cfg.Port = "70000"

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid port error")
	}
}

func TestDatabaseConfigInvalidSSLMode(t *testing.T) {
	cfg := validDatabaseConfig()
	cfg.SSLMode = "invalid"

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid SSL mode error")
	}
}

func TestDSNWithSpecialCharacters(t *testing.T) {
	db := validDatabaseConfig()

	db.User = "test@user"
	db.Password = "p@ss:w/ord?#%"

	cfg := Config{
		DB: db,
	}

	parsed, err := url.Parse(cfg.DSN())

	if err != nil {
		t.Fatalf("invalid DSN: %v", err)
	}

	if parsed.User.Username() != db.User {
		t.Fatal("username was not preserved")
	}

	password, ok := parsed.User.Password()

	if !ok || password != db.Password {
		t.Fatal("password was not preserved")
	}

	if parsed.Query().Get("sslmode") != db.SSLMode {
		t.Fatal("SSL mode was not preserved")
	}
}

func TestValidateIntegerEnv(t *testing.T) {
	t.Setenv("TEST_CONFIG_INTEGER", "invalid")

	if err := validateIntegerEnv(
		"TEST_CONFIG_INTEGER", 1,
	); err == nil {
		t.Fatal("expected invalid integer error")
	}
}

func TestValidateIntegerEnvMinimum(t *testing.T) {
	t.Setenv("TEST_CONFIG_INTEGER", "-1")

	if err := validateIntegerEnv(
		"TEST_CONFIG_INTEGER", 0,
	); err == nil {
		t.Fatal("expected minimum value error")
	}
}

func TestValidateWorkerMissingRabbitMQ(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("RABBITMQ_URL", "")

	cfg := Config{
		MailProviderType: "mock",
	}

	err := cfg.ValidateWorker()

	if err == nil {
		t.Fatal("expected missing RabbitMQ configuration")
	}

	if !strings.Contains(err.Error(), "RABBITMQ_URL") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateWorkerMockProvider(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("RABBITMQ_URL", "amqp://localhost:5672/")

	cfg := Config{
		MailProviderType: "mock",
	}

	if err := cfg.ValidateWorker(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateEnvironmentPerf(t *testing.T) {
	t.Setenv("APP_ENV", "perf")

	if err := validateEnvironment(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateEnvironmentInvalid(t *testing.T) {
	t.Setenv("APP_ENV", "invalid")

	if err := validateEnvironment(); err == nil {
		t.Fatal("expected invalid environment error")
	}
}
