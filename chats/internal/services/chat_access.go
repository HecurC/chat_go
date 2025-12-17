package services

import (
	"errors"

	"discord-go/internal/db"
	"discord-go/internal/models"
)

func IsUserInChat(userID, chatID uint) error {
	var member models.ChatMember
	err := db.DB.Where("user_id = ? AND chat_id = ?", userID, chatID).First(&member).Error
	if err != nil {
		return errors.New("access denied")
	}
	return nil
}
