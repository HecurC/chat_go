package models

type ChatMember struct {
	ID     uint `gorm:"primaryKey" json:"id"`
	UserID uint `json:"user_id"`
	ChatID uint `json:"chat_id"`
}
