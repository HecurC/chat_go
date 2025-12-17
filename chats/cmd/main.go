package main

import (
	"log"

	"discord-go/internal/api/handlers"
	"discord-go/internal/db"
	"discord-go/internal/models"
	"discord-go/internal/ws"

	"github.com/gin-gonic/gin"
)

func main() {

	db.Connect()

	if err := db.DB.AutoMigrate(
		&models.Chat{},
		&models.ChatMember{},
		&models.Message{},
		&models.Room{},
	); err != nil {
		log.Fatal("migration failed:", err)
	}

	hub := ws.NewHub()
	go hub.Run()

	r := gin.Default()

	r.POST("/chats", handlers.CreateChat)
	r.GET("/chats", handlers.GetChats)
	r.PUT("/chats/:id", handlers.UpdateChat)
	r.DELETE("/chats/:id", handlers.DeleteChat)
	r.POST("api/chats/private", handlers.CreatePrivateChat)

	r.POST("api/messages", handlers.CreateMessage)
	r.GET("api/chats/:id/messages", handlers.GetChatMessages)

	r.GET("api/ws/chats/:id", handlers.ChatWS(hub))

	if err := r.Run(":80"); err != nil {
		log.Fatal("server failed:", err)
	}
}
