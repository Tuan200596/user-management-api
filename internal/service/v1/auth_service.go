package v1service

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Tuan200596/user-management-api/internal/db/sqlc"
	"github.com/Tuan200596/user-management-api/internal/repository"
	"github.com/Tuan200596/user-management-api/internal/utils"
	"github.com/Tuan200596/user-management-api/pgk/auth"
	"github.com/Tuan200596/user-management-api/pgk/cache"
	"github.com/Tuan200596/user-management-api/pgk/mail"
	"github.com/Tuan200596/user-management-api/pgk/rabbitmq"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"
)

type authService struct {
	userRepo     repository.UserRepository
	tokenService auth.TokenService
	cacheService cache.RedisCacheService
	mailService  mail.EmailProviderService
	rabbitmq     rabbitmq.RabbitMQService
}

type LoginAttempt struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	mu              sync.Mutex
	clients         = make(map[string]*LoginAttempt)
	LoginAttemptTTL = 1 * time.Minute
	MaxLoginAttempt = 5
)

func NewAuthService(repo repository.UserRepository, tokenService auth.TokenService, cacheService cache.RedisCacheService, mailService mail.EmailProviderService, rabbitmqService rabbitmq.RabbitMQService) *authService {
	return &authService{
		userRepo:     repo,
		tokenService: tokenService,
		cacheService: cacheService,
		mailService:  mailService,
		rabbitmq:     rabbitmqService,
	}
}

func (as *authService) getClientIP(ctx *gin.Context) string {
	ip := ctx.ClientIP()
	if ip == "" {
		ip = ctx.Request.RemoteAddr
	}

	return ip
}

func (as *authService) getLoginAttempt(ip string) *rate.Limiter {
	mu.Lock()
	defer mu.Unlock()

	client, exists := clients[ip]
	if !exists {
		limiter := rate.NewLimiter(rate.Limit(float32(MaxLoginAttempt)/float32(LoginAttemptTTL.Seconds())), MaxLoginAttempt)
		newClient := &LoginAttempt{limiter, time.Now()}
		clients[ip] = newClient
		return limiter
	}

	client.lastSeen = time.Now()
	return client.limiter
}

func (as *authService) checkLoginAttempt(ip string) error {
	limiter := as.getLoginAttempt(ip)

	if !limiter.Allow() {
		return utils.NewError("Too many login attempts. Please retry again later", utils.ErrCodeTooManyRequests)
	}

	return nil
}

func (as *authService) CleanupClients(ip string) {
	mu.Lock()
	defer mu.Unlock()
	delete(clients, ip)
}

func (as *authService) Login(
	ctx *gin.Context,
	email, password string,
) (string, string, int, error) {
	requestContext := ctx.Request.Context()

	ip := as.getClientIP(ctx)

	if err := as.checkLoginAttempt(ip); err != nil {
		return "", "", 0, err
	}

	email = utils.NormalizeString(email)

	user, err := as.userRepo.GetByEmail(
		requestContext,
		email,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", 0, utils.NewError(
			"Invalid email or password",
			utils.ErrCodeUnauthorized,
		)
	}

	if err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to retrieve user",
			utils.ErrCodeInternal,
		)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.UserPassword),
		[]byte(password),
	); err != nil {
		return "", "", 0, utils.NewError(
			"Invalid email or password",
			utils.ErrCodeUnauthorized,
		)
	}

	if user.UserStatus != 1 ||
		user.UserDeletedAt.Valid {
		return "", "", 0, utils.NewError(
			"User account is unavailable",
			utils.ErrCodeUnauthorized,
		)
	}

	accessToken, err := as.tokenService.GenerateAccessToken(
		user,
	)
	if err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to generate access token",
			utils.ErrCodeInternal,
		)
	}

	refreshToken, err := as.tokenService.GenerateRefreshToken(
		user,
	)
	if err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to generate refresh token",
			utils.ErrCodeInternal,
		)
	}

	if err := as.tokenService.StoreRefreshToken(
		refreshToken,
	); err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to store refresh token",
			utils.ErrCodeInternal,
		)
	}

	as.CleanupClients(ip)

	return accessToken,
		refreshToken.Token,
		int(auth.AccessTokenTTL.Seconds()),
		nil
}

func (as *authService) Logout(
	ctx *gin.Context,
	refreshToken string,
) error {
	authHeader := ctx.GetHeader("Authorization")

	scheme, accessToken, ok := strings.Cut(
		authHeader,
		" ",
	)

	accessToken = strings.TrimSpace(accessToken)

	if !ok ||
		!strings.EqualFold(scheme, "Bearer") ||
		accessToken == "" {
		return utils.NewError(
			"Missing or invalid Authorization header",
			utils.ErrCodeUnauthorized,
		)
	}

	payload, jti, err := as.tokenService.ParseAccessToken(
		accessToken,
	)
	if err != nil {
		return err
	}

	token, err := as.tokenService.ValidateRefreshToken(
		refreshToken,
	)
	if err != nil {
		return err
	}

	accessUserUUID, err := uuid.Parse(payload.UserUUID)
	if err != nil {
		return utils.NewError(
			"Invalid access token user",
			utils.ErrCodeUnauthorized,
		)
	}

	refreshUserUUID, err := uuid.Parse(token.UserUUID)
	if err != nil {
		return utils.NewError(
			"Invalid refresh token user",
			utils.ErrCodeUnauthorized,
		)
	}

	if accessUserUUID != refreshUserUUID {
		return utils.NewError(
			"Token ownership mismatch",
			utils.ErrCodeUnauthorized,
		)
	}

	_, claims, err := as.tokenService.ParseToken(
		accessToken,
	)
	if err != nil {
		return err
	}

	expiration, err := claims.GetExpirationTime()
	if err != nil || expiration == nil {
		return utils.NewError(
			"Invalid token expiration",
			utils.ErrCodeUnauthorized,
		)
	}

	ttl := time.Until(expiration.Time)

	if ttl <= 0 {
		return utils.NewError(
			"Access token expired",
			utils.ErrCodeUnauthorized,
		)
	}

	blacklistKey := "blacklist:" + jti

	if err := as.cacheService.Set(
		blacklistKey,
		"revoked",
		ttl,
	); err != nil {
		return utils.WrapError(
			err,
			"Unable to revoke access token",
			utils.ErrCodeInternal,
		)
	}

	if err := as.tokenService.RevokeRefreshToken(
		refreshToken,
	); err != nil {
		return utils.WrapError(
			err,
			"Unable to revoke refresh token",
			utils.ErrCodeInternal,
		)
	}

	return nil
}

func (as *authService) RefreshToken(
	ctx *gin.Context,
	refreshTokenString string,
) (string, string, int, error) {
	requestContext := ctx.Request.Context()

	token, err := as.tokenService.ValidateRefreshToken(
		refreshTokenString,
	)
	if err != nil {
		return "", "", 0, err
	}

	userUUID, err := uuid.Parse(token.UserUUID)
	if err != nil || userUUID == uuid.Nil {
		return "", "", 0, utils.NewError(
			"Invalid refresh token user",
			utils.ErrCodeUnauthorized,
		)
	}

	user, err := as.userRepo.GetByUuid(
		requestContext,
		userUUID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", 0, utils.NewError(
			"User not found",
			utils.ErrCodeUnauthorized,
		)
	}

	if err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to retrieve user",
			utils.ErrCodeInternal,
		)
	}

	if user.UserStatus != 1 ||
		user.UserDeletedAt.Valid {
		return "", "", 0, utils.NewError(
			"User account is unavailable",
			utils.ErrCodeUnauthorized,
		)
	}

	accessToken, err := as.tokenService.GenerateAccessToken(
		user,
	)
	if err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to generate access token",
			utils.ErrCodeInternal,
		)
	}

	refreshToken, err := as.tokenService.GenerateRefreshToken(
		user,
	)
	if err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to generate refresh token",
			utils.ErrCodeInternal,
		)
	}

	if err := as.tokenService.RevokeRefreshToken(
		refreshTokenString,
	); err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to revoke refresh token",
			utils.ErrCodeInternal,
		)
	}

	if err := as.tokenService.StoreRefreshToken(
		refreshToken,
	); err != nil {
		return "", "", 0, utils.WrapError(
			err,
			"Unable to store refresh token",
			utils.ErrCodeInternal,
		)
	}

	return accessToken,
		refreshToken.Token,
		int(auth.AccessTokenTTL.Seconds()),
		nil
}

func (as *authService) RequestForgotPassword(ctx *gin.Context, email string) error {
	context := ctx.Request.Context()

	rateLimitKey := fmt.Sprintf("reset:ratelimit:%s", email)
	if exists, err := as.cacheService.Exists(rateLimitKey); err == nil && exists {
		return utils.NewError("Please wait before requesting anothoer password reset", utils.ErrCodeTooManyRequests)
	}

	user, err := as.userRepo.GetByEmail(context, email)
	if err != nil {
		return utils.NewError("Email not found", utils.ErrCodeNotFound)
	}

	token, err := utils.GenerateRandomString(16)
	if err != nil {
		return utils.NewError("Failed to generate reset token", utils.ErrCodeInternal)
	}

	err = as.cacheService.Set("reset:"+token, user.UserUuid, time.Hour)
	if err != nil {
		return utils.NewError("Failed to store reset token", utils.ErrCodeInternal)
	}

	err = as.cacheService.Set(rateLimitKey, "1", 5*time.Minute)
	if err != nil {
		return utils.NewError("Failed to store rate limit reset password", utils.ErrCodeInternal)
	}

	resetLink := fmt.Sprintf("http://abc.com/view-to-reset-password?token=%s", token)

	mailContent := &mail.Email{
		To: []mail.Address{
			{Email: email},
		},
		Subject: "Password Reset Request",
		Text: fmt.Sprintf("Hi %s, \n\n You requested to reset your password. Please click the link below to reset it:\n%s\n\n The link will expire in 1 hour. \n\n Best regard, \nCode With Tuan Team",
			user.UserEmail,
			resetLink),
	}

	// Cần update thành Publish vào RabbitMQ
	if err := as.rabbitmq.Publish(ctx, "auth_email_queue", mailContent); err != nil {
		return utils.NewError("Failed to send password reset email", utils.ErrCodeInternal)
	}

	// if err := as.mailService.SendMail(context, mailContent); err != nil {
	// 	return utils.NewError("Failed to send passwod reset email", utils.ErrCodeInternal)
	// }

	return nil
}

func (as *authService) ResetPassword(
	ctx *gin.Context,
	token, password string,
) error {
	requestContext := ctx.Request.Context()

	if token == "" {
		return utils.NewError(
			"Invalid or expired token",
			utils.ErrCodeNotFound,
		)
	}

	cacheKey := "reset:" + token

	var userUUIDStr string

	err := as.cacheService.Get(
		cacheKey,
		&userUUIDStr,
	)

	if errors.Is(err, redis.Nil) {
		return utils.NewError(
			"Invalid or expired token",
			utils.ErrCodeNotFound,
		)
	}

	if err != nil {
		return utils.WrapError(
			err,
			"Unable to retrieve reset token",
			utils.ErrCodeInternal,
		)
	}

	if userUUIDStr == "" {
		return utils.NewError(
			"Invalid or expired token",
			utils.ErrCodeNotFound,
		)
	}

	userUUID, err := uuid.Parse(userUUIDStr)

	if err != nil || userUUID == uuid.Nil {
		return utils.NewError(
			"Invalid reset token data",
			utils.ErrCodeInternal,
		)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return utils.WrapError(
			err,
			"Unable to hash password",
			utils.ErrCodeInternal,
		)
	}

	input := sqlc.UpdatePasswordParams{
		UserPassword: string(hashedPassword),
		UserUuid:     userUUID,
	}

	_, err = as.userRepo.UpdatePassword(
		requestContext,
		input,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return utils.NewError(
			"User not found",
			utils.ErrCodeNotFound,
		)
	}

	if err != nil {
		return utils.WrapError(
			err,
			"Unable to update password",
			utils.ErrCodeInternal,
		)
	}

	if err := as.cacheService.Clear(cacheKey); err != nil {
		return utils.WrapError(
			err,
			"Unable to invalidate reset token",
			utils.ErrCodeInternal,
		)
	}

	return nil
}
