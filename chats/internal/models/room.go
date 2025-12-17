package models

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	RoomName        string    `json:"room_name"`
	QuantityUsers   int       `json:"quantity_users"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	Admin           string    `json:"admin"`
	Description     string    `json:"description"`
	MaxParticipants int       `json:"max_participants"`
	ChatID          uint      `json:"chat_id"`
}

func (r *Room) BeforeCreate(tx interface{}) error {
	r.ID = uuid.New()
	return nil
}
