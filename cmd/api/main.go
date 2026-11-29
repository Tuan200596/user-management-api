package main

import (
	"path/filepath"

	"github.com/Tuan200596/user-management-api/internal/app"
	"github.com/Tuan200596/user-management-api/internal/config"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/joho/godotenv"
)

func main() {
	// // Load .env file
	// if err := godotenv.Load(".env"); err != nil {
	// 	log.Println("No .env file found, using system environment variables")
	// }

	rootDir := utils.MustGetWorkingDir()

	logFile := filepath.Join(rootDir, "internal/logs/app.log")

	logger.InitLogger(logger.LoggerConfig{
		Level:      "info",
		Filename:   logFile,
		MaxSize:    1,
		MaxBackups: 5,
		MaxAge:     5,
		Compress:   true,
		IsDev:      utils.GetEnv("APP_EVN", "development"),
	})

	if err := godotenv.Load(filepath.Join(rootDir, ".env")); err != nil {
		logger.Log.Warn().Msg("No .env file found")
	} else {
		logger.Log.Info().Msg("Loaded successfully .env in api process")
	}

	appLogger := utils.NewLoggerWithPath("logs/app.log", "info")
	logger.Log = appLogger

	// Initialize configuration
	cfg := config.NewConfig()

	// Initialize application
	application, err := app.NewApplication(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("Failed to initialize application")
	}

	// Start server
	if err := application.Run(); err != nil {
		logger.Log.Fatal().Err(err).Msg("Application run failed")
	}
}

// C:\Users\DELL\Downloads\RestAPI\lesson12-project-shopping-carts
