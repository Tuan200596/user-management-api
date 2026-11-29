package middleware

import (
	"bytes"
	"net/http"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func RecoveryMiddleware(
	recoveryLogger *zerolog.Logger,
) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if recover() == nil {
				return
			}

			stack := debug.Stack()

			recoveryLogger.Error().
				Str(
					"trace_id",
					logger.GetTraceID(ctx.Request.Context()),
				).
				Str("route", ctx.FullPath()).
				Str("method", ctx.Request.Method).
				Str("client_ip", ctx.ClientIP()).
				Str("stack_at", ExtractFirstAppStackLine(stack)).
				Msg("Application panic recovered")

			if ctx.Writer.Written() {
				ctx.Abort()
				return
			}

			ctx.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{
					"code":    "INTERNAL_SERVER_ERROR",
					"message": "Please try again later.",
				},
			)
		}()

		ctx.Next()
	}
}

var stackLineRegex = regexp.MustCompile(
	`(.+\.go:\d+)`,
)

func ExtractFirstAppStackLine(stack []byte) string {
	lines := bytes.Split(stack, []byte("\n"))

	for _, line := range lines {
		if !bytes.Contains(line, []byte(".go")) {
			continue
		}

		if bytes.Contains(line, []byte("/runtime/")) ||
			bytes.Contains(line, []byte("/debug/")) ||
			bytes.Contains(line, []byte("recovery_middleware.go")) {
			continue
		}

		cleanLine := strings.TrimSpace(string(line))
		match := stackLineRegex.FindStringSubmatch(cleanLine)

		if len(match) > 1 {
			return match[1]
		}
	}

	return ""
}
