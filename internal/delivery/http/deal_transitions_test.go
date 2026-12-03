package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestDealTransitionAllowed(t *testing.T) {
	cases := []struct {
		initiator     bool
		current, next string
		want          bool
	}{
		{true, "accepted", "completed", true},
		{true, "accepted", "disputed", true},
		{true, "accepted", "cancelled", true},
		{true, "pending", "cancelled", true},
		{true, "accepted", "rejected", false}, // учень після уроку не повертає собі хвилини
		{true, "pending", "accepted", false},  // учень не приймає власну заявку
		{true, "disputed", "rejected", false}, // зі спору виводить лише адмін
		{true, "cancel_requested", "cancelled", false},
		{false, "pending", "accepted", true},
		{false, "pending", "rejected", true},
		{false, "cancel_requested", "cancelled", true},
		{false, "accepted", "completed", false}, // ментор не платить собі сам
		{false, "accepted", "rejected", false},
		{false, "disputed", "completed", false},
	}
	for _, c := range cases {
		if got := dealTransitionAllowed(c.initiator, c.current, c.next); got != c.want {
			t.Errorf("initiator=%v %s -> %s: %v, want %v", c.initiator, c.current, c.next, got, c.want)
		}
	}
}

func (stubUseCase) UpdateDealStatus(context.Context, string, string, *time.Time) error { return nil }

// Через справжню таблицю маршрутів: стаб-угода в статусі accepted, owner — учень, master — ментор.
func TestDealStatusRolesOnRoutes(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	router := gin.New()
	NewHandler(stubUseCase{}).InitRoutes(router)

	cases := []struct {
		user, status string
		want         int
	}{
		{"master", "completed", http.StatusForbidden},
		{"owner", "rejected", http.StatusForbidden},
		{"owner", "completed", http.StatusOK},
	}
	for _, tc := range cases {
		token := sign(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.MapClaims{
			"user_id": tc.user, "role": "user", "exp": time.Now().Add(time.Hour).Unix(),
		})
		req := httptest.NewRequest(http.MethodPut, "/api/deals/d-1/status", strings.NewReader(`{"status":"`+tc.status+`"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s -> %s: %d, want %d (%s)", tc.user, tc.status, w.Code, tc.want, w.Body.String())
		}
	}
}
