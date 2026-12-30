package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/card0re/synapse/internal/auth"
	"github.com/card0re/synapse/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret-not-used-anywhere-real"

func init() { gin.SetMode(gin.TestMode) }

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestUserOwnershipMiddleware(t *testing.T) {
	cases := []struct {
		name       string
		param      string
		route      string
		requestURL string
		tokenUser  string
		role       string
		email      string
		want       int
	}{
		{"власник проходить", "id", "/users/:id", "/users/u-1", "u-1", "user", "", http.StatusOK},
		{"чужий акаунт — 403", "id", "/users/:id", "/users/u-2", "u-1", "user", "", http.StatusForbidden},
		{"адмін проходить скрізь", "id", "/users/:id", "/users/u-2", "u-1", "admin", "owner@example.com", http.StatusOK},
		{"роль admin без пошти — 403", "id", "/users/:id", "/users/u-2", "u-1", "admin", "", http.StatusForbidden},
		{"параметр :userId теж охороняється", "userId", "/users/profile/:userId", "/users/profile/u-2", "u-1", "user", "", http.StatusForbidden},
		{"параметр :user_id теж охороняється", "user_id", "/deals/incoming/:user_id", "/deals/incoming/u-2", "u-1", "user", "", http.StatusForbidden},
		{"невідомий параметр не відкриває доступ", "nope", "/users/:id", "/users/u-1", "u-1", "user", "", http.StatusForbidden},
	}

	t.Setenv("ADMIN_EMAIL", "owner@example.com")

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET(tc.route, func(c *gin.Context) {
				c.Set("userId", tc.tokenUser)
				c.Set("userRole", tc.role)
				c.Set("userEmail", tc.email)
				c.Next()
			}, UserOwnershipMiddleware(tc.param), func(c *gin.Context) {
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.requestURL, nil))
			if w.Code != tc.want {
				t.Errorf("отримано %d, очікувалось %d", w.Code, tc.want)
			}
		})
	}
}

func TestAuthMiddlewareRejectsBadTokens(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	valid := jwt.MapClaims{"user_id": "u-1", "role": "user", "exp": time.Now().Add(time.Hour).Unix()}

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"валідний HS256", "Bearer " + sign(t, jwt.SigningMethodHS256, []byte(testSecret), valid), http.StatusOK},
		{"без заголовка", "", http.StatusUnauthorized},
		{"не Bearer", "Token abc", http.StatusUnauthorized},
		{"чужий секрет", "Bearer " + sign(t, jwt.SigningMethodHS256, []byte("wrong"), valid), http.StatusUnauthorized},
		{"alg=none", "Bearer " + sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, valid), http.StatusUnauthorized},
		{"прострочений", "Bearer " + sign(t, jwt.SigningMethodHS256, []byte(testSecret),
			jwt.MapClaims{"user_id": "u-1", "exp": time.Now().Add(-time.Hour).Unix()}), http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/x", AuthMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Errorf("отримано %d, очікувалось %d", w.Code, tc.want)
			}
		})
	}
}

type adminStub struct {
	domain.UserUseCase
	user *domain.User
}

func (adminStub) SessionRevoked(context.Context, string, time.Time) (bool, error) {
	return false, nil
}

func (s adminStub) GetUserByID(context.Context, string) (*domain.User, error) {
	if s.user == nil {
		return nil, errors.New("немає такого користувача")
	}
	return s.user, nil
}

func TestRequireAdminBindsToOneEmail(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	t.Setenv("ADMIN_EMAIL", "owner@example.com")
	exp := time.Now().Add(time.Hour).Unix()

	dbUser := func(email string, banned bool) *domain.User {
		return &domain.User{ID: "u-1", Email: &email, IsBanned: banned}
	}
	adminClaims := func() jwt.MapClaims {
		return jwt.MapClaims{"user_id": "u-1", "role": "admin", "email": "owner@example.com", "exp": exp}
	}

	for _, tc := range []struct {
		name   string
		claims jwt.MapClaims
		user   *domain.User
		want   int
	}{
		{"звичайний користувач", jwt.MapClaims{"user_id": "u-1", "role": "user", "exp": exp}, dbUser("owner@example.com", false), http.StatusForbidden},
		{"старий токен: роль є, пошти немає", jwt.MapClaims{"user_id": "u-1", "role": "admin", "exp": exp}, dbUser("owner@example.com", false), http.StatusForbidden},
		{"чужа пошта в токені", jwt.MapClaims{"user_id": "u-1", "role": "admin", "email": "someone@example.com", "exp": exp}, dbUser("someone@example.com", false), http.StatusForbidden},
		{"у базі вже інша пошта", adminClaims(), dbUser("someone@example.com", false), http.StatusForbidden},
		{"акаунт без пошти", adminClaims(), &domain.User{ID: "u-1"}, http.StatusForbidden},
		{"користувача не знайдено", adminClaims(), nil, http.StatusForbidden},
		{"адміна забанено", adminClaims(), dbUser("owner@example.com", true), http.StatusForbidden},
		{"справжній адмін", adminClaims(), dbUser("owner@example.com", false), http.StatusOK},
		{"пошта в іншому регістрі", jwt.MapClaims{"user_id": "u-1", "role": "admin", "email": "Owner@Example.com", "exp": exp}, dbUser("OWNER@example.com", false), http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(adminStub{user: tc.user})

			r := gin.New()
			r.GET("/a", AuthMiddleware(), h.RequireAdmin(), func(c *gin.Context) { c.Status(http.StatusOK) })
			req := httptest.NewRequest(http.MethodGet, "/a", nil)
			req.Header.Set("Authorization", "Bearer "+sign(t, jwt.SigningMethodHS256, []byte(testSecret), tc.claims))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.want {
				t.Errorf("отримано %d, очікувалось %d", w.Code, tc.want)
			}
		})
	}
}

func TestOwnershipBypassNeedsTheAdminEmail(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	t.Setenv("ADMIN_EMAIL", "owner@example.com")
	exp := time.Now().Add(time.Hour).Unix()

	for _, tc := range []struct {
		name   string
		claims jwt.MapClaims
		want   int
	}{
		{"роль без пошти", jwt.MapClaims{"user_id": "me", "role": "admin", "exp": exp}, http.StatusForbidden},
		{"роль і пошта адміна", jwt.MapClaims{"user_id": "me", "role": "admin", "email": "owner@example.com", "exp": exp}, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.GET("/u/:id", AuthMiddleware(), UserOwnershipMiddleware("id"), func(c *gin.Context) { c.Status(http.StatusOK) })
			req := httptest.NewRequest(http.MethodGet, "/u/stranger", nil)
			req.Header.Set("Authorization", "Bearer "+sign(t, jwt.SigningMethodHS256, []byte(testSecret), tc.claims))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.want {
				t.Errorf("отримано %d, очікувалось %d", w.Code, tc.want)
			}
		})
	}
}

func TestAllowedOriginsIgnoresBlanks(t *testing.T) {
	t.Setenv("CORS_ORIGINS", " https://preview.example , , https://staging.example ,")

	got := AllowedOrigins()
	want := []string{
		"https://synapse.tel",
		"https://www.synapse.tel",
		"https://preview.example",
		"https://staging.example",
	}

	if len(got) != len(want) {
		t.Fatalf("отримано %v, очікувалось %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("origin %d: %q, очікувалось %q", i, got[i], want[i])
		}
	}

	t.Setenv("CORS_ORIGINS", "")
	if len(AllowedOrigins()) != 2 {
		t.Error("без CORS_ORIGINS мають лишитись тільки два продакшн-origin")
	}
}

func TestRejectBannedBlocksImmediately(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	exp := time.Now().Add(time.Hour).Unix()
	claims := jwt.MapClaims{"user_id": "u-1", "role": "user", "exp": exp}

	for _, tc := range []struct {
		name string
		user *domain.User
		want int
	}{
		{"звичайний користувач проходить", &domain.User{ID: "u-1"}, http.StatusOK},
		{"забанений — 403", &domain.User{ID: "u-1", IsBanned: true}, http.StatusForbidden},
		{"видалений акаунт — 401", nil, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(adminStub{user: tc.user})

			r := gin.New()
			r.GET("/x", AuthMiddleware(), h.RejectBanned(), func(c *gin.Context) { c.Status(http.StatusOK) })
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			req.Header.Set("Authorization", "Bearer "+sign(t, jwt.SigningMethodHS256, []byte(testSecret), claims))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.want {
				t.Errorf("отримано %d, очікувалось %d", w.Code, tc.want)
			}
		})
	}
}

func TestLimiterCountsPerKey(t *testing.T) {
	l := newLimiter(2, time.Minute)

	if !l.allow("a") || !l.allow("a") {
		t.Fatal("перші дві спроби мали пройти")
	}
	if l.allow("a") {
		t.Error("третя спроба пройшла, хоча ліміт два")
	}
	if !l.allow("b") {
		t.Error("інший ключ має власний лічильник")
	}

	l.reset("a")
	if !l.allow("a") {
		t.Error("після reset лічильник мав початись наново")
	}

	short := newLimiter(1, time.Minute)
	if !short.allow("") || !short.allow("") {
		t.Error("порожній ключ не повинен блокуватись")
	}
}

func TestLimiterForgetsAfterWindow(t *testing.T) {
	l := newLimiter(1, time.Millisecond)

	if !l.allow("a") {
		t.Fatal("перша спроба мала пройти")
	}
	if l.allow("a") {
		t.Fatal("друга спроба в тому ж вікні мала впертись у ліміт")
	}
	time.Sleep(5 * time.Millisecond)
	if !l.allow("a") {
		t.Error("після вікна лічильник мав скинутись")
	}
}

func TestLimiterWindowIsNotExtendedByTraffic(t *testing.T) {
	l := newLimiter(2, 60*time.Millisecond)
	deadline := time.Now().Add(400 * time.Millisecond)
	passed := 0
	for time.Now().Before(deadline) {
		if l.allow("wifi") {
			passed++
		}
		time.Sleep(10 * time.Millisecond)
	}
	if passed < 6 {
		t.Errorf("за сім вікон пройшло %d спроб: постійний трафік сам себе блокує", passed)
	}
}

func TestSchoolWifiCanSignIn(t *testing.T) {
	r := gin.New()
	r.POST("/login", RateLimitAuth(), func(c *gin.Context) { c.Status(http.StatusOK) })
	for i := 1; i <= 35; i++ {
		req := httptest.NewRequest(http.MethodPost, "/login", nil)
		req.RemoteAddr = "192.0.2.77:1000"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("клас за одним Wi-Fi: вхід №%d отримав %d", i, w.Code)
		}
	}
}

type revokedStub struct{ stubUseCase }

func (revokedStub) SessionRevoked(_ context.Context, _ string, issuedAt time.Time) (bool, error) {
	return time.Since(issuedAt) > time.Hour, nil
}

func TestRevokedSessionIsRejected(t *testing.T) {
	t.Setenv("JWT_SECRET_KEY", testSecret)
	r := gin.New()
	r.GET("/x", AuthMiddleware(), NewHandler(revokedStub{}).RejectBanned(), func(c *gin.Context) { c.Status(http.StatusOK) })
	for age, want := range map[time.Duration]int{0: http.StatusOK, 2 * time.Hour: http.StatusUnauthorized} {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set("Authorization", "Bearer "+sign(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.MapClaims{
			"user_id": "u-1", "exp": time.Now().Add(auth.TokenTTL - age).Unix(),
		}))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Errorf("токен віком %v: %d, очікувалось %d", age, w.Code, want)
		}
	}
}
