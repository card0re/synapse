package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/card0re/synapse/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
)

func TestWSTokenComesFromHeaderNotURL(t *testing.T) {
	for _, tc := range []struct {
		name     string
		protocol string
		query    string
		want     string
	}{
		{"токен після мітки", "bearer, jwt.abc.def", "", "jwt.abc.def"},
		{"без пробілу", "bearer,jwt.abc.def", "", "jwt.abc.def"},
		{"сама лише мітка", "bearer", "", ""},
		{"заголовка немає", "", "", ""},

		{"токен в адресі не приймається", "", "?token=jwt.abc.def", ""},
		{"заголовок сильніший за адресу", "bearer, from.header", "?token=from.url", "from.header"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/ws"+tc.query, nil)
			if tc.protocol != "" {
				r.Header.Set("Sec-WebSocket-Protocol", tc.protocol)
			}
			if got := wsToken(r); got != tc.want {
				t.Errorf("отримано %q, очікувалось %q", got, tc.want)
			}
		})
	}
}

type chatStub struct {
	stubUseCase
	banned atomic.Bool
}

func (s *chatStub) GetUserByID(_ context.Context, id string) (*domain.User, error) {
	return &domain.User{ID: id, IsBanned: id == "bad" && s.banned.Load()}, nil
}
func (s *chatStub) IsBlockedBy(context.Context, string, string) bool { return false }
func (s *chatStub) ToggleBan(context.Context, string) error {
	s.banned.Store(true)
	return nil
}
func (s *chatStub) SaveMessage(_ context.Context, m *domain.Message) error {
	m.ID, m.CreatedAt = 77, time.Now()
	return nil
}
func (s *chatStub) EditMessage(_ context.Context, id int, sender, _, _ string) (bool, error) {
	return id == 77 && sender == "anna", nil
}
func (s *chatStub) ReactToMessage(_ context.Context, id int, _, _, _ string) (bool, error) {
	return id == 77, nil
}

func chatServer(t *testing.T, stub *chatStub) func(user string) (*websocket.Conn, int) {
	t.Helper()
	t.Setenv("JWT_SECRET_KEY", testSecret)
	router := gin.New()
	NewHandler(stub).InitRoutes(router)
	srv := httptest.NewServer(router)
	t.Cleanup(srv.Close)
	return func(user string) (*websocket.Conn, int) {
		token := sign(t, jwt.SigningMethodHS256, []byte(testSecret), jwt.MapClaims{"user_id": user, "exp": time.Now().Add(time.Hour).Unix()})
		d := websocket.Dialer{Subprotocols: []string{"bearer", token}}
		c, resp, err := d.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/api/ws", nil)
		if err != nil {
			if resp == nil {
				t.Fatal(err)
			}
			return nil, resp.StatusCode
		}
		t.Cleanup(func() { c.Close() })
		time.Sleep(50 * time.Millisecond)
		return c, resp.StatusCode
	}
}

func receive(t *testing.T, c *websocket.Conn) map[string]any {
	t.Helper()
	var m map[string]any
	c.SetReadDeadline(time.Now().Add(time.Second))
	if err := c.ReadJSON(&m); err != nil {
		return map[string]any{"type": "closed"}
	}
	return m
}

func TestChatUsesStoredIDsAndGuardsEdits(t *testing.T) {
	dial := chatServer(t, &chatStub{})
	anna, _ := dial("anna")
	bob, _ := dial("bob")

	anna.WriteJSON(map[string]any{"action": "send", "receiver_id": "bob", "text": "привіт"})
	if m := receive(t, bob); m["type"] != "new_message" || m["id"] != float64(77) {
		t.Fatalf("повідомлення без id з бази: %v", m)
	}
	receive(t, anna)

	bob.WriteJSON(map[string]any{"action": "edit", "id": 77, "receiver_id": "anna", "text": "підміна"})
	if m := receive(t, bob); m["type"] != "error" {
		t.Errorf("чужу правку розіслано: %v", m)
	}
	bob.WriteJSON(map[string]any{"action": "reaction", "id": 77, "receiver_id": "anna", "reaction": "👍"})
	if m := receive(t, anna); m["type"] != "reaction_message" || m["reaction"] != "👍" {
		t.Errorf("реакція не дійшла: %v", m)
	}
}

func TestChatLimitsMessageSize(t *testing.T) {
	dial := chatServer(t, &chatStub{})
	anna, _ := dial("anna")
	anna.WriteJSON(map[string]any{"action": "send", "receiver_id": "bob", "text": strings.Repeat("ї", maxMessageRunes)})
	if m := receive(t, anna); m["type"] != "new_message" {
		t.Errorf("допустиме повідомлення відхилено: %v", m["type"])
	}
	anna.WriteJSON(map[string]any{"action": "send", "receiver_id": "bob", "text": strings.Repeat("ї", maxMessageRunes+1)})
	if m := receive(t, anna); m["type"] != "error" {
		t.Errorf("задовге повідомлення прийнято: %v", m["type"])
	}
	anna.WriteJSON(map[string]any{"action": "send", "receiver_id": "bob", "text": strings.Repeat("x", 5<<20)})
	if m := receive(t, anna); m["type"] != "closed" {
		t.Errorf("п'ять мегабайтів прочитано: %v", m["type"])
	}
}

func TestBanStopsChatImmediately(t *testing.T) {
	stub := &chatStub{}
	dial := chatServer(t, stub)
	bad, _ := dial("bad")
	stub.banned.Store(true)
	bad.WriteJSON(map[string]any{"action": "send", "receiver_id": "bob", "text": "спам"})
	if m := receive(t, bad); m["type"] == "new_message" {
		t.Error("забанений написав у чат")
	}
	if _, code := dial("bad"); code != http.StatusForbidden {
		t.Errorf("забанений підключився знову: %d", code)
	}
}
