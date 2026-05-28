package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"semplapipak/backend/internal/config"
	"semplapipak/backend/internal/handlers"
	"semplapipak/backend/internal/models"
	"semplapipak/backend/internal/services"
)

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Next()
	}
}

func CORS(cfg config.Config) gin.HandlerFunc {
	return cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}

func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

func RateLimit(r rate.Limit, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(r, burst)
	return func(c *gin.Context) {
		if !limiter.Allow() {
			handlers.Fail(c, http.StatusTooManyRequests, "RATE_LIMITED", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func Auth(auth *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenValue, err := c.Cookie("session")
		if err != nil || strings.TrimSpace(tokenValue) == "" {
			handlers.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			c.Abort()
			return
		}
		claims, err := auth.ParseToken(tokenValue)
		if err != nil {
			handlers.Fail(c, http.StatusUnauthorized, "UNAUTHORIZED", nil)
			c.Abort()
			return
		}
		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

func RequireRole(roles ...models.Role) gin.HandlerFunc {
	allowed := map[models.Role]bool{}
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *gin.Context) {
		roleValue, exists := c.Get("role")
		role, ok := roleValue.(models.Role)
		if !exists || !ok || !allowed[role] {
			handlers.Fail(c, http.StatusForbidden, "FORBIDDEN", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
