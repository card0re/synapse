package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/card0re/synapse/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestDealTransitionAllowed(t *testing.T) {
	teach := domain.Deal{InitiatorID: "student", ReceiverID: "teacher", StudentID: "student", TeacherID: "teacher"}
	learn := domain.Deal{InitiatorID: "teacher", ReceiverID: "student", StudentID: "student", TeacherID: "teacher"}
	cases := []struct {
		deal              domain.Deal
		me, current, next string
		want              bool
	}{
		{teach, "student", "pending", "cancelled", true},
		{teach, "student", "pending", "accepted", false},
		{teach, "teacher", "pending", "accepted", true},
		{teach, "teacher", "pending", "rejected", true},
		{learn, "teacher", "pending", "cancelled", true},
		{learn, "teacher", "pending", "accepted", false},
		{learn, "student", "pending", "accepted", true},
		{learn, "student", "pending", "rejected", true},
		{teach, "stranger", "pending", "accepted", false},
	}
	for _, d := range []domain.Deal{teach, learn} {
		for _, c := range []struct {
			me, current, next string
			want              bool
		}{
			{"student", "accepted", "completed", true},
			{"student", "accepted", "disputed", true},
			{"student", "accepted", "cancelled", true},
			{"student", "accepted", "rejected", false},
			{"student", "disputed", "rejected", false},
			{"student", "cancel_requested", "cancelled", false},
			{"teacher", "cancel_requested", "cancelled", true},
			{"teacher", "cancel_requested", "accepted", true},
			{"teacher", "accepted", "completed", false},
			{"teacher", "accepted", "rejected", false},
			{"teacher", "disputed", "completed", false},
		} {
			cases = append(cases, struct {
				deal              domain.Deal
				me, current, next string
				want              bool
			}{d, c.me, c.current, c.next, c.want})
		}
	}
	for _, c := range cases {
		c.deal.Status = c.current
		if got := dealTransitionAllowed(&c.deal, c.me, c.next); got != c.want {
			t.Errorf("%s (заявник %s) %s -> %s: %v, want %v", c.me, c.deal.InitiatorID, c.current, c.next, got, c.want)
		}
	}
}

type ruleStub struct{ stubUseCase }

func (ruleStub) UpdateDealStatus(context.Context, string, string, *time.Time) error {
	return domain.RuleError("недостатньо хвилин на балансі")
}

func TestDealRuleReachesTheUser(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	router := gin.New()
	NewHandler(ruleStub{}).InitRoutes(router)
	req := httptest.NewRequest(http.MethodPut, "/api/deals/d-1/status", strings.NewReader(`{"status":"completed"}`))
	req.Header.Set("Authorization", "Bearer "+sign(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.MapClaims{
		"user_id": "owner", "role": "user", "exp": time.Now().Add(time.Hour).Unix(),
	}))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "недостатньо хвилин") {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
}

func (stubUseCase) UpdateDealStatus(context.Context, string, string, *time.Time) error { return nil }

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
