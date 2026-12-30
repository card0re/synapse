package http

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/card0re/synapse/internal/auth"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		log.Fatal("КРИТИЧНО: JWT_SECRET_KEY не задано")
	}
	return []byte(secret)
}

func AllowedOrigins() []string {
	origins := []string{"https://synapse.tel", "https://www.synapse.tel"}
	for _, o := range strings.Split(os.Getenv("CORS_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return origins
}

func (h *Handler) RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		deny := func() {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Доступ заборонено: тільки для адміністраторів"})
		}

		if !isAdmin(c) {
			deny()
			return
		}

		user, err := h.userUC.GetUserByID(c.Request.Context(), currentUserID(c))
		if err != nil || user == nil || user.Email == nil || !auth.IsAdminEmail(*user.Email) {
			deny()
			return
		}
		if user.IsBanned {
			deny()
			return
		}

		c.Next()
	}
}

type counter struct {
	count   int
	started time.Time
}

type limiter struct {
	mu     sync.Mutex
	seen   map[string]*counter
	limit  int
	window time.Duration
}

func newLimiter(limit int, window time.Duration) *limiter {
	return &limiter{seen: map[string]*counter{}, limit: limit, window: window}
}

func (l *limiter) allow(key string) bool {
	if key == "" {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if len(l.seen) > 10000 {
		for k, c := range l.seen {
			if now.Sub(c.started) > l.window {
				delete(l.seen, k)
			}
		}
	}

	c, ok := l.seen[key]
	if !ok || now.Sub(c.started) > l.window {
		l.seen[key] = &counter{count: 1, started: now}
		return true
	}
	c.count++
	return c.count <= l.limit
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	delete(l.seen, key)
	l.mu.Unlock()
}

var loginAttempts = newLimiter(10, 15*time.Minute)

var perUserLimit = newLimiter(300, time.Minute)

func RateLimitPerUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !perUserLimit.allow(currentUserID(c)) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Забагато запитів. Зачекайте хвилину."})
			return
		}
		c.Next()
	}
}

func (h *Handler) sessionStatus(ctx context.Context, userID string, issuedAt time.Time) (int, string) {
	user, err := h.userUC.GetUserByID(ctx, userID)
	if err != nil || user == nil {
		return http.StatusUnauthorized, "Недійсний токен"
	}
	if user.IsBanned {
		return http.StatusForbidden, "Акаунт заблоковано адміністрацією"
	}
	if revoked, err := h.userUC.SessionRevoked(ctx, userID, issuedAt); err != nil || revoked {
		return http.StatusUnauthorized, "Недійсний токен"
	}
	return http.StatusOK, ""
}

func (h *Handler) RejectBanned() gin.HandlerFunc {
	return func(c *gin.Context) {
		if code, text := h.sessionStatus(c.Request.Context(), currentUserID(c), c.GetTime("issuedAt")); code != http.StatusOK {
			c.AbortWithStatusJSON(code, gin.H{"error": text})
			return
		}
		c.Next()
	}
}

func issuedAt(claims jwt.MapClaims) time.Time {
	exp, err := claims.GetExpirationTime()
	if err != nil || exp == nil {
		return time.Time{}
	}
	return exp.Add(-auth.TokenTTL)
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Потрібна авторизація"})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Неправильний формат токена"})
			c.Abort()
			return
		}

		tokenString := parts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return getJWTSecret(), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Недійсний токен"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if ok {
			c.Set("userId", claims["user_id"])
			c.Set("userRole", claims["role"])
			c.Set("userEmail", claims["email"])
			c.Set("issuedAt", issuedAt(claims))
		}

		c.Next()
	}
}

func UserOwnershipMiddleware(param string) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqUserID := c.Param(param)
		if reqUserID == "" {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ заборонено: не вказано ID"})
			c.Abort()
			return
		}
		tokenUserIDVal, exists := c.Get("userId")

		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ заборонено: немає інформації про користувача"})
			c.Abort()
			return
		}

		tokenUserID := fmt.Sprintf("%v", tokenUserIDVal)

		if reqUserID != tokenUserID && !isAdmin(c) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Доступ заборонено: ви не можете керувати чужим акаунтом"})
			c.Abort()
			return
		}
		c.Next()
	}
}

var ipAttempts = newLimiter(60, time.Minute)

func RateLimitAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !ipAttempts.allow(c.ClientIP()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Занадто багато спроб. Зачекайте хвилину."})
			return
		}
		c.Next()
	}
}
