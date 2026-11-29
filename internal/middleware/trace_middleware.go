package middleware

import (
	"context"

	"github.com/Tuan200596/user-management-api/pgk/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const traceIDHeader = "X-Trace-Id"

func TraceMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		traceID := ctx.GetHeader(traceIDHeader)

		parsedID, err := uuid.Parse(traceID)

		if err != nil {
			traceID = uuid.NewString()
		} else {
			traceID = parsedID.String()
		}

		requestContext := context.WithValue(
			ctx.Request.Context(),
			logger.TraceIdKey,
			traceID,
		)

		ctx.Request = ctx.Request.WithContext(
			requestContext,
		)

		ctx.Writer.Header().Set(
			traceIDHeader,
			traceID,
		)

		ctx.Set(
			string(logger.TraceIdKey),
			traceID,
		)

		ctx.Next()
	}
}
