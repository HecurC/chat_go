package services

import (
	"discord-go/internal/db"
	"discord-go/internal/models"
)

func FindExistingPrivateChat(user1, user2 uint) (models.Chat, bool, error) {
	var chats []models.Chat
	if err := db.DB.Where("is_private = ?", true).Find(&chats).Error; err != nil {
		return models.Chat{}, false, err
	}

	for _, ch := range chats {
		var members []models.ChatMember
		if err := db.DB.Where("chat_id = ?", ch.ID).Find(&members).Error; err != nil {
			return models.Chat{}, false, err
		}
		if len(members) != 2 {
			continue
		}
		ids := map[uint]bool{members[0].UserID: true, members[1].UserID: true}
		if ids[user1] && ids[user2] {
			return ch, true, nil
		}
	}
	return models.Chat{}, false, nil
}
