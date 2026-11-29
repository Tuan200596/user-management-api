package middleware

import (
	"net/http"
	"time"

	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func LoggerMiddleware(httpLogger *zerolog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()

		ctx.Next()

		duration := time.Since(start)
		statusCode := ctx.Writer.Status()

		var event *zerolog.Event

		switch {
		case statusCode >= http.StatusInternalServerError:
			event = httpLogger.Error()

		case statusCode >= http.StatusBadRequest:
			event = httpLogger.Warn()

		default:
			event = httpLogger.Info()
		}

		event.
			Str("trace_id", logger.GetTraceID(ctx.Request.Context())).
			Str("method", ctx.Request.Method).
			Str("route", ctx.FullPath()).
			Str("client_ip", ctx.ClientIP()).
			Int("status_code", statusCode).
			Int("response_size", ctx.Writer.Size()).
			Int64("duration_ms", duration.Milliseconds()).
			Msg("HTTP request completed")
	}
}
