package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Tuan200596/user-management-api/internal/config"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/Tuan200596/user-management-api/pgk/mail"
	"github.com/Tuan200596/user-management-api/pgk/rabbitmq"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
)

const (
	emailQueueName        = "auth_email_queue"
	workerShutdownTimeout = 10 * time.Second
)

type Worker struct {
	rabbitMQ    rabbitmq.RabbitMQService
	mailService mail.EmailProviderService
	logger      *zerolog.Logger
}

func NewWorker(cfg *config.Config) (*Worker, error) {
	workerLogger := utils.NewLoggerWithPath(
		"worker.log",
		"info",
	)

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
		return nil, errors.New(
			"RABBITMQ_URL is required",
		)
	}

	rabbitMQService, err := rabbitmq.NewRabbitMQService(
		rabbitmqURL,
		workerLogger,
	)
	if err != nil {
		return nil, errors.New(
			"failed to initialize RabbitMQ service",
		)
	}

	return &Worker{
		rabbitMQ:    rabbitMQService,
		mailService: mailService,
		logger:      workerLogger,
	}, nil
}

func (w *Worker) Start(ctx context.Context) error {
	handler := func(body []byte) error {
		var email mail.Email

		if err := json.Unmarshal(body, &email); err != nil {
			w.logger.Error().
				Msg("Invalid email queue message")

			return errors.New(
				"invalid email queue message",
			)
		}

		if err := w.mailService.SendMail(ctx, &email); err != nil {
			w.logger.Error().
				Msg("Failed to send email")

			return errors.New(
				"failed to send email",
			)
		}

		w.logger.Info().
			Msg("Email sent successfully")

		return nil
	}

	if err := w.rabbitMQ.Consume(
		ctx,
		emailQueueName,
		handler,
	); err != nil {
		return fmt.Errorf(
			"start email consumer: %w",
			err,
		)
	}

	w.logger.Info().
		Str("queue", emailQueueName).
		Msg("Worker started")

	<-ctx.Done()

	w.logger.Info().
		Msg("Worker context cancelled")

	return ctx.Err()
}

func (w *Worker) Shutdown() error {
	w.logger.Info().
		Msg("Shutting down worker")

	if err := w.rabbitMQ.Close(); err != nil {
		return fmt.Errorf(
			"close RabbitMQ connection: %w",
			err,
		)
	}

	w.logger.Info().
		Msg("RabbitMQ connection closed")

	return nil
}

func run() error {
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
		return errors.New(
			"failed to load environment configuration",
		)
	}

	cfg := config.NewConfig()

	if err := cfg.ValidateWorker(); err != nil {
		return fmt.Errorf(
			"invalid worker configuration: %w",
			err,
		)
	}

	worker, err := NewWorker(cfg)
	if err != nil {
		return fmt.Errorf(
			"initialize worker: %w",
			err,
		)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGHUP,
	)
	defer stop()

	workerErr := make(chan error, 1)

	go func() {
		workerErr <- worker.Start(ctx)
	}()

	var runErr error

	select {
	case <-ctx.Done():
		logger.Log.Info().
			Msg("Shutdown signal received")

	case err := <-workerErr:
		if err != nil &&
			!errors.Is(err, context.Canceled) {
			runErr = err
		}
	}

	stop()

	shutdownDone := make(chan error, 1)

	go func() {
		shutdownDone <- worker.Shutdown()
	}()

	timer := time.NewTimer(workerShutdownTimeout)
	defer timer.Stop()

	select {
	case err := <-shutdownDone:
		if err != nil {
			return errors.Join(runErr, err)
		}

	case <-timer.C:
		return errors.Join(
			runErr,
			errors.New("worker shutdown timed out"),
		)
	}

	logger.Log.Info().
		Msg("Worker process terminated")

	return runErr
}

func main() {
	if err := run(); err != nil {
		logger.Log.Error().
			Err(err).
			Msg("Worker process failed")

		os.Exit(1)
	}
}
