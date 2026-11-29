package main

import (
	"errors"
	"io/fs"

	"github.com/Tuan200596/user-management-api/internal/app"
	"github.com/Tuan200596/user-management-api/internal/config"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/joho/godotenv"
)

func main() {
	envErr := godotenv.Load()

	logger.Log = utils.NewLoggerWithPath(
		"app.log",
		"info",
	)

	switch {
	case envErr == nil:
		logger.Log.Info().
			Msg("Loaded environment configuration")

	case errors.Is(envErr, fs.ErrNotExist):
		logger.Log.Info().
			Msg("Using system environment variables")

	default:
		logger.Log.Fatal().
			Msg("Failed to load environment configuration")
	}

	cfg := config.NewConfig()

	if err := cfg.ValidateAPI(); err != nil {
		logger.Log.Fatal().
			Err(err).
			Msg("Invalid API configuration")
	}

	application, err := app.NewApplication(cfg)
	if err != nil {
		logger.Log.Fatal().
			Err(err).
			Msg("Failed to initialize application")
	}

	if err := application.Run(); err != nil {
		logger.Log.Fatal().
			Err(err).
			Msg("Application run failed")
	}
}
