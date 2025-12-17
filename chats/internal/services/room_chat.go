package services

import (
	"discord-go/internal/db"
	"discord-go/internal/models"
)

func CreateRoomWithChat(room *models.Room) error {
	chat := models.Chat{
		Name:      room.RoomName,
		IsPrivate: false,
	}

	if err := db.DB.Create(&chat).Error; err != nil {
		return err
	}

	room.ChatID = chat.ID
	return db.DB.Create(room).Error
}
