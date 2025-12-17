package handlers

import (
	"net/http"
	"strconv"

	"discord-go/internal/db"
	"discord-go/internal/models"
	"discord-go/internal/services"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateMessage(c *gin.Context) {
	var msg models.Message
	if err := c.ShouldBindJSON(&msg); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// заменить на айди с аутента!!!!
	userID := msg.UserID

	if err := services.IsUserInChat(userID, msg.ChatID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	msg.CreatedAt = time.Now()
	if err := db.DB.Create(&msg).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save failed"})
		return
	}
	c.JSON(http.StatusOK, msg)
}

func GetChatMessages(c *gin.Context) {
	chatIDStr := c.Param("id")
	chatID64, _ := strconv.ParseUint(chatIDStr, 10, 64)
	chatID := uint(chatID64)

	// заменить на айди с аутента!!!!
	userID := uint(1)

	if err := services.IsUserInChat(userID, chatID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "access denied"})
		return
	}

	var messages []models.Message
	db.DB.Where("chat_id = ?", chatID).Order("id asc").Find(&messages)
	c.JSON(http.StatusOK, messages)
}
