package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Tuan200596/user-management-api/internal/config"
	"github.com/Tuan200596/user-management-api/internal/db"
	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/internal/routes"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/internal/validation"
	"github.com/Tuan200596/user-management-api/pgk/auth"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/Tuan200596/user-management-api/pgk/mail"
	"github.com/Tuan200596/user-management-api/pgk/metrics"
	"github.com/Tuan200596/user-management-api/pgk/rabbitmq"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
)

type Module interface {
	Routes() routes.Route
}

type Application struct {
	config *config.Config
	router *gin.Engine
	module []Module
}

type ModuleContext struct {
	DB    sqlc.Querier
	Redis *redis.Client
}

func NewApplication(
	cfg *config.Config,
) (*Application, error) {
	if err := validation.InitValidator(); err != nil {
		return nil, fmt.Errorf(
			"initialize validator: %w",
			err,
		)
	}

	r := gin.New()
	r.Use(gin.CustomRecoveryWithWriter(nil, func(ctx *gin.Context, _ any) {
		ctx.AbortWithStatus(http.StatusInternalServerError)
	}))

	r.Use(metrics.GinMiddleware())

	if err := db.InitDB(); err != nil {
		return nil, fmt.Errorf(
			"initialize database: %w",
			err,
		)
	}

	// Register PostgreSQL connection pool metrics.
	prometheus.MustRegister(
		metrics.NewPgxPoolCollector(db.DBPool),
	)

	redisClient, err := config.NewRedisClient()
	if err != nil {
		return nil, fmt.Errorf(
			"initialize Redis: %w",
			err,
		)
	}

	logger.Log.Info().Msg("Connected to Redis")

	cacheRedisService := cache.NewRedisCacheService(
		redisClient,
	)

	tokenService, err := auth.NewJWTService(
		cacheRedisService,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize JWT service: %w",
			err,
		)
	}

	mailLogger := utils.NewLoggerWithPath(
		"mail.log",
		"info",
	)

	factory, err := mail.NewProviderFactory(
		mail.ProviderType(cfg.MailProviderType),
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize mail provider factory: %w",
			err,
		)
	}

	mailService, err := mail.NewMailService(
		cfg,
		mailLogger,
		factory,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize mail service: %w",
			err,
		)
	}

	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		return nil, fmt.Errorf(
			"RABBITMQ_URL is required",
		)
	}

	rabbitmqLogger := utils.NewLoggerWithPath(
		"worker.log",
		"info",
	)

	rabbitmqService, err := rabbitmq.NewRabbitMQService(
		rabbitmqURL,
		rabbitmqLogger,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"initialize RabbitMQ service: %w",
			err,
		)
	}

	metrics.StartServer(
		utils.GetEnv("METRICS_ADDR", ""),
	)

	ctx := &ModuleContext{
		DB:    db.DB,
		Redis: redisClient,
	}

	modules := []Module{
		NewUserModule(ctx),
		NewAuthModule(
			ctx,
			tokenService,
			cacheRedisService,
			mailService,
			rabbitmqService,
		),
	}

	routes.RegisterRoutes(
		r,
		tokenService,
		cacheRedisService,
		getModuleRoutes(modules)...,
	)

	return &Application{
		config: cfg,
		router: r,
		module: modules,
	}, nil
}

func (a *Application) Run() error {
	srv := &http.Server{
		Addr:    a.config.ServerAddress,
		Handler: a.router,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGHUP,
	)
	defer signal.Stop(quit)

	go func() {
		logger.Log.Info().Msgf(
			"Server is running at: %s",
			a.config.ServerAddress,
		)

		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			logger.Log.Fatal().
				Err(err).
				Msg("Failed to start server")
		}
	}()

	<-quit

	logger.Log.Warn().
		Msg("Shutdown signal received")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf(
			"shutdown server: %w",
			err,
		)
	}

	logger.Log.Info().
		Msg("Server exited gracefully")

	return nil
}

func getModuleRoutes(
	modules []Module,
) []routes.Route {
	routeList := make([]routes.Route, len(modules))

	for i, module := range modules {
		routeList[i] = module.Routes()
	}

	return routeList
}
