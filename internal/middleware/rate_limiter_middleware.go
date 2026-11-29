package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"golang.org/x/time/rate"
)

type Client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	mu      sync.Mutex
	clients = make(map[string]*Client)
)

const (
	clientCleanupInterval = time.Minute
	clientIdleTimeout     = 3 * time.Minute
	rateLimitLogTTL       = 3 * time.Second
)

var rateLimitLogCache = sync.Map{}

func getClientIP(ctx *gin.Context) string {
	ip := ctx.ClientIP()
	if ip == "" {
		ip = ctx.Request.RemoteAddr
	}

	return ip
}

func getRateLimiter(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	client, exists := clients[ip]

	if !exists {
		requestSec := utils.GetIntEnv(
			"RATE_LIMITER_REQUEST_SEC", 5,
		)

		burst := utils.GetIntEnv(
			"RATE_LIMITER_REQUEST_BURST", 10,
		)

		limiter := rate.NewLimiter(
			rate.Limit(requestSec),
			burst,
		)

		clients[ip] = &Client{
			limiter:  limiter,
			lastSeen: time.Now(),
		}

		return limiter
	}

	client.lastSeen = time.Now()

	return client.limiter
}

// CleanupClients removes inactive rate limiter clients.
func CleanupClients() {
	for {
		time.Sleep(clientCleanupInterval)

		mu.Lock()

		for ip, client := range clients {
			if time.Since(client.lastSeen) > clientIdleTimeout {
				delete(clients, ip)
			}
		}

		mu.Unlock()
	}
}

func RateLimiterMiddleware(
	rateLimiterLogger *zerolog.Logger,
) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ip := getClientIP(ctx)
		limiter := getRateLimiter(ip)

		if !limiter.Allow() {
			if shouldLogRateLimit(ip) {
				rateLimiterLogger.Warn().
					Str("method", ctx.Request.Method).
					Str("route", ctx.FullPath()).
					Str("client_ip", ip).
					Int("status_code", http.StatusTooManyRequests).
					Msg("Rate limit exceeded")
			}

			ctx.AbortWithStatusJSON(
				http.StatusTooManyRequests,
				gin.H{
					"error":   "Too many requests",
					"message": "Rate limit exceeded. Please try again later.",
				},
			)

			return
		}

		ctx.Next()
	}
}

func shouldLogRateLimit(ip string) bool {
	now := time.Now()

	if val, ok := rateLimitLogCache.Load(ip); ok {
		if lastLogged, ok := val.(time.Time); ok &&
			now.Sub(lastLogged) < rateLimitLogTTL {
			return false
		}
	}

	rateLimitLogCache.Store(ip, now)

	return true
}
