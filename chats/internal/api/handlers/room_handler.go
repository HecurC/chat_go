package handlers

import (
	"net/http"

	"discord-go/internal/db"
	"discord-go/internal/models"

	"github.com/gin-gonic/gin"
)

func CreateRoom(c *gin.Context) {
	var room models.Room
	if err := c.ShouldBindJSON(&room); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// room.ChatID должен быть передан или создан заранее
	if room.ChatID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chat_id is required"})
		return
	}

	if err := db.DB.Create(&room).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create room"})
		return
	}

	c.JSON(http.StatusOK, room)
}

func GetRooms(c *gin.Context) {
	var rooms []models.Room
	db.DB.Find(&rooms)
	c.JSON(http.StatusOK, rooms)
}

func GetRoomByID(c *gin.Context) {
	id := c.Param("id")

	var room models.Room
	if err := db.DB.First(&room, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "room not found"})
		return
	}

	c.JSON(http.StatusOK, room)
}

func DeleteRoom(c *gin.Context) {
	id := c.Param("id")
	db.DB.Delete(&models.Room{}, "id = ?", id)
	c.Status(http.StatusNoContent)
}
