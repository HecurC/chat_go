package handlers

import (
	"net/http"
	"strconv"

	"discord-go/internal/db"
	"discord-go/internal/models"
	"discord-go/internal/services"

	"github.com/gin-gonic/gin"
)

func CreateChat(c *gin.Context) {
	var chat models.Chat
	if err := c.ShouldBindJSON(&chat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := db.DB.Create(&chat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create failed"})
		return
	}
	c.JSON(http.StatusOK, chat)
}

func GetChats(c *gin.Context) {
	var chats []models.Chat
	db.DB.Find(&chats)
	c.JSON(http.StatusOK, chats)
}

func UpdateChat(c *gin.Context) {
	idStr := c.Param("id")
	id64, _ := strconv.ParseUint(idStr, 10, 64)
	var chat models.Chat
	if err := db.DB.First(&chat, uint(id64)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "chat not found"})
		return
	}
	var input models.Chat
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	chat.Name = input.Name
	chat.IsPrivate = input.IsPrivate
	db.DB.Save(&chat)
	c.JSON(http.StatusOK, chat)
}

func DeleteChat(c *gin.Context) {
	idStr := c.Param("id")
	id64, _ := strconv.ParseUint(idStr, 10, 64)
	db.DB.Delete(&models.Chat{}, uint(id64))
	c.Status(http.StatusNoContent)
}

func CreatePrivateChat(c *gin.Context) {
	var req struct {
		UserID1 uint `json:"user_id_1"`
		UserID2 uint `json:"user_id_2"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if ch, found, err := services.FindExistingPrivateChat(req.UserID1, req.UserID2); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	} else if found {
		c.JSON(http.StatusOK, ch)
		return
	}

	chat := models.Chat{IsPrivate: true}
	if err := db.DB.Create(&chat).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create chat failed"})
		return
	}

	db.DB.Create(&models.ChatMember{UserID: req.UserID1, ChatID: chat.ID})
	db.DB.Create(&models.ChatMember{UserID: req.UserID2, ChatID: chat.ID})

	c.JSON(http.StatusOK, chat)
}
