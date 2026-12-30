package auth

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID string, verifiedEmail string) (string, error) {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return "", errors.New("JWT_SECRET_KEY не задан в .env")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    EffectiveRole(verifiedEmail),
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}
	if IsAdminEmail(verifiedEmail) {
		claims["email"] = strings.TrimSpace(verifiedEmail)
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
