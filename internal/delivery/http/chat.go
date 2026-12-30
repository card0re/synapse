package http

import (
	"context"
	"fmt"
	"github.com/card0re/synapse/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"log"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const wsTokenProtocol = "bearer"

func wsToken(r *http.Request) string {
	for _, p := range websocket.Subprotocols(r) {
		if p != wsTokenProtocol {
			return p
		}
	}
	return ""
}

var upgrader = websocket.Upgrader{
	Subprotocols: []string{wsTokenProtocol},
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		for _, allowed := range AllowedOrigins() {
			if origin == allowed {
				return true
			}
		}
		return false
	},
}

const (
	maxMessageRunes = 10000
	maxFrameBytes   = 128 << 10
)

type ChatManager struct {
	clients map[string]map[*websocket.Conn]bool
	mu      sync.Mutex
}

var manager = ChatManager{
	clients: make(map[string]map[*websocket.Conn]bool),
}

var rateLimiter = struct {
	sync.Mutex
	lastMessage map[string]time.Time
}{lastMessage: make(map[string]time.Time)}

func (h *Handler) WebSocketChat(c *gin.Context) {
	tokenString := wsToken(c.Request)
	if tokenString == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Токен не надано"})
		return
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return getJWTSecret(), nil
	})

	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Недійсний токен"})
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Помилка читання токена"})
		return
	}

	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Невалідний ID користувача"})
		return
	}

	issued := issuedAt(claims)
	if code, text := h.sessionStatus(c.Request.Context(), userID, issued); code != http.StatusOK {
		c.JSON(code, gin.H{"error": text})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(maxFrameBytes)

	manager.mu.Lock()
	if manager.clients[userID] == nil {
		manager.clients[userID] = make(map[*websocket.Conn]bool)
	}
	manager.clients[userID][conn] = true
	manager.mu.Unlock()

	defer func() {
		manager.mu.Lock()
		delete(manager.clients[userID], conn)
		if len(manager.clients[userID]) == 0 {
			delete(manager.clients, userID)

			rateLimiter.Lock()
			delete(rateLimiter.lastMessage, userID)
			rateLimiter.Unlock()
		}
		manager.mu.Unlock()
	}()

	fail := func(text string) {
		sendTo(conn, map[string]interface{}{"type": "error", "text": text})
	}

	for {
		var incoming struct {
			Action      string `json:"action"`
			ID          int64  `json:"id"`
			ReceiverID  string `json:"receiver_id"`
			Text        string `json:"text"`
			Reaction    string `json:"reaction"`
			ReplyToID   int64  `json:"reply_to_id"`
			ReplyToText string `json:"reply_to_text"`
		}
		if err := conn.ReadJSON(&incoming); err != nil {
			break
		}
		ctx, receiverID, text := context.Background(), incoming.ReceiverID, incoming.Text

		if code, reason := h.sessionStatus(ctx, userID, issued); code != http.StatusOK {
			fail("🚫 " + reason)
			break
		}
		if h.userUC.IsBlockedBy(ctx, userID, receiverID) {
			fail("🚫 Неможливо надіслати. Користувач вас заблокував.")
			continue
		}
		if h.userUC.IsBlockedBy(ctx, receiverID, userID) {
			fail("🚫 Ви заблокували цього користувача. Розблокуйте, щоб писати.")
			continue
		}
		if utf8.RuneCountInString(text) > maxMessageRunes || utf8.RuneCountInString(incoming.ReplyToText) > maxMessageRunes {
			fail(fmt.Sprintf("Повідомлення задовге: максимум %d символів.", maxMessageRunes))
			continue
		}

		switch incoming.Action {
		case "", "send":
			if receiverID == "" || strings.TrimSpace(text) == "" {
				continue
			}
			rateLimiter.Lock()
			tooFast := time.Since(rateLimiter.lastMessage[userID]) < time.Second
			if !tooFast {
				rateLimiter.lastMessage[userID] = time.Now()
			}
			rateLimiter.Unlock()
			if tooFast {
				fail("⏳ Зачекайте 1 секунду...")
				continue
			}

			msg := domain.Message{SenderID: userID, ReceiverID: receiverID, Text: text}
			if validMessageID(incoming.ReplyToID) {
				msg.ReplyToID = &incoming.ReplyToID
				msg.ReplyToText = &incoming.ReplyToText
			}
			if err := h.userUC.SaveMessage(ctx, &msg); err != nil {
				log.Printf("chat save: %v", err)
				fail("Не вдалося надіслати повідомлення. Спробуйте ще раз.")
				continue
			}

			response := map[string]interface{}{
				"type": "new_message", "id": msg.ID, "sender_id": userID, "receiver_id": receiverID,
				"text": text, "created_at": msg.CreatedAt, "is_read": false, "reaction": "",
				"reply_to_id": msg.ReplyToID, "reply_to_text": msg.ReplyToText,
			}
			broadcastToUser(receiverID, response)
			broadcastToUser(userID, response)

		case "edit":
			if strings.TrimSpace(text) == "" || !validMessageID(incoming.ID) {
				continue
			}
			if ok, err := h.userUC.EditMessage(ctx, int(incoming.ID), userID, receiverID, text); err != nil || !ok {
				fail("Не вдалося змінити повідомлення.")
				continue
			}
			response := map[string]interface{}{"type": "edit_message", "id": incoming.ID, "text": text, "sender_id": userID}
			broadcastToUser(receiverID, response)
			broadcastToUser(userID, response)

		case "reaction":
			if !validMessageID(incoming.ID) || utf8.RuneCountInString(incoming.Reaction) > 16 {
				continue
			}
			if ok, err := h.userUC.ReactToMessage(ctx, int(incoming.ID), userID, receiverID, incoming.Reaction); err != nil || !ok {
				fail("Не вдалося зберегти реакцію.")
				continue
			}
			response := map[string]interface{}{"type": "reaction_message", "id": incoming.ID, "reaction": incoming.Reaction, "sender_id": userID}
			broadcastToUser(receiverID, response)
			broadcastToUser(userID, response)

		case "typing":
			broadcastToUser(receiverID, map[string]interface{}{"type": "typing", "sender_id": userID})
		}
	}
}

func validMessageID(id int64) bool {
	return id > 0 && id <= math.MaxInt32
}

func writeLocked(conn *websocket.Conn, payload interface{}) {
	conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	if err := conn.WriteJSON(payload); err != nil {
		conn.Close()
	}
}

func sendTo(conn *websocket.Conn, payload interface{}) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	writeLocked(conn, payload)
}

func broadcastToUser(userID string, payload interface{}) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	for conn := range manager.clients[userID] {
		writeLocked(conn, payload)
	}
}

func disconnectUser(userID string) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	for conn := range manager.clients[userID] {
		conn.Close()
	}
}
