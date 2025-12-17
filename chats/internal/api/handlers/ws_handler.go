package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"discord-go/internal/db"
	"discord-go/internal/models"
	"discord-go/internal/services"
	"discord-go/internal/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ChatWS(hub *ws.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		chatID64, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		chatID := uint(chatID64)

		userID64, _ := strconv.ParseUint(c.Query("user_id"), 10, 64)
		userID := uint(userID64)
		if userID == 0 {

			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id required"})
			return
		}

		if err := services.IsUserInChat(userID, chatID); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		client := &ws.Client{
			Conn:   conn,
			Send:   make(chan []byte, 256),
			ChatID: chatID,
			UserID: userID,
		}

		hub.Register(client)

		go func() {
			for msg := range client.Send {
				if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
					return
				}
			}
		}()

		for {
			_, b, err := conn.ReadMessage()
			if err != nil {
				break
			}

			var incoming ws.WSMessage
			if err := json.Unmarshal(b, &incoming); err != nil {

				continue
			}

			incoming.ChatID = chatID
			incoming.UserID = userID

			msg := models.Message{
				ChatID:  incoming.ChatID,
				UserID:  incoming.UserID,
				Content: incoming.Content,
			}
			if err := db.DB.Create(&msg).Error; err != nil {

			} else {

				out, _ := json.Marshal(msg)
				hub.Broadcast(chatID, out)
			}
		}

		hub.Unregister(client)
		conn.Close()
	}
}
