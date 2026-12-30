package auth

import (
	"os"
	"strings"
)

const defaultAdminEmail = "admin@invalid"

func AdminEmail() string {
	if e := strings.TrimSpace(os.Getenv("ADMIN_EMAIL")); e != "" {
		return e
	}
	return defaultAdminEmail
}

func IsAdminEmail(email string) bool {
	email = strings.TrimSpace(email)
	return email != "" && strings.EqualFold(email, AdminEmail())
}

func EffectiveRole(verifiedEmail string) string {
	if IsAdminEmail(verifiedEmail) {
		return "admin"
	}
	return "user"
}
