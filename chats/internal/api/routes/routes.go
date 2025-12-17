package routes

import (
	"discord-go/internal/api/handlers"
	"discord-go/internal/ws"

	"github.com/gin-gonic/gin"
)

func Setup() {
	r := gin.Default()

	hub := ws.NewHub()
	go hub.Run()

	api := r.Group("/api")
	{
		api.GET("/ws/chats/:id", handlers.ChatWS(hub))
	}

	r.Run(":8080")
}
