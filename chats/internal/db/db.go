package db

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	host := "localhost"
	port := "5432"
	user := "postgres"
	password := "postgres!!1$"
	dbname := "discord"

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Println("failed to connect database:", err)
		log.Println("DSN used:", dsn)
		log.Println("Tip: check that PostgreSQL is running and credentials are correct.")
		os.Exit(1)
	}
}
