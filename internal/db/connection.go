package db

import (
	"context"
	"fmt"
	"time"

	"github.com/Tuan200596/user-management-api/internal/config"
	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/Tuan200596/user-management-api/pgk/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
)

var (
	DB     sqlc.Querier
	DBPool *pgxpool.Pool
)

func InitDB() error {
	connStr := config.NewConfig().DNS()

	conf, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return fmt.Errorf("invalid database configuration")
	}

	// Enable SQL tracing only when explicitly requested.
	if utils.GetIntEnv("PERF_SQL_TRACE", 0) == 1 {
		sqlLogger := utils.NewLoggerWithPath(
			"sql.log",
			"info",
		)

		conf.ConnConfig.Tracer = &tracelog.TraceLog{
			Logger: &pgx.PgxZerologTracer{
				Logger:         *sqlLogger,
				SlowQueryLimit: 500 * time.Millisecond,
			},
			LogLevel: tracelog.LogLevelInfo,
		}
	}

	// PostgreSQL connection pool configuration.
	conf.MaxConns = 50
	conf.MinConns = 5
	conf.MaxConnLifetime = 30 * time.Minute
	conf.MaxConnIdleTime = 5 * time.Minute
	conf.HealthCheckPeriod = time.Minute

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return fmt.Errorf("failed to create database pool")
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return fmt.Errorf("database ping failed")
	}

	DBPool = pool
	DB = sqlc.New(pool)

	logger.Log.Info().
		Msg("Connected to PostgreSQL")

	return nil
}
