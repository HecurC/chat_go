package models

type Chat struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Name      string `json:"name"`
	IsPrivate bool   `json:"is_private"`
}
