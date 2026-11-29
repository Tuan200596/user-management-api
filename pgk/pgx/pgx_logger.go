package pgx

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/jackc/pgx/v5/tracelog"
	"github.com/rs/zerolog"
)

type PgxZerologTracer struct {
	Logger         zerolog.Logger
	SlowQueryLimit time.Duration
}

var sqlcNameRegex = regexp.MustCompile(
	`(?m)^\s*-- name:\s*(\w+)\s*:(\w+)`,
)

func (t *PgxZerologTracer) Log(
	ctx context.Context,
	level tracelog.LogLevel,
	msg string,
	data map[string]any,
) {
	duration, _ := data["time"].(time.Duration)

	var event *zerolog.Event

	switch {
	case level == tracelog.LogLevelError:
		event = t.Logger.Error()

	case level == tracelog.LogLevelWarn:
		event = t.Logger.Warn()

	case msg == "Query" && duration > t.SlowQueryLimit:
		event = t.Logger.Warn()

	case msg == "Query":
		event = t.Logger.Info()

	default:
		return
	}

	if !event.Enabled() {
		return
	}

	event.
		Str("trace_id", logger.GetTraceID(ctx)).
		Str("event", msg).
		Int64("duration_ms", duration.Milliseconds())

	if msg == "Query" {
		sql, _ := data["sql"].(string)
		matches := sqlcNameRegex.FindStringSubmatch(sql)

		if len(matches) == 3 {
			event.
				Str("query_name", matches[1]).
				Str("query_type", strings.ToUpper(matches[2]))
		}

		event.Bool(
			"slow_query",
			duration > t.SlowQueryLimit,
		)
	}

	if data["err"] != nil {
		event.Bool("failed", true)
	}

	event.Msg("PostgreSQL operation completed")
}
