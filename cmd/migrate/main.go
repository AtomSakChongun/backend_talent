package main

import (
	"log"

	"talent/database"
	"talent/internal/adapter/outbound/postgres"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(&postgres.UserModel{}, &postgres.ProjectModel{}); err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	log.Println("migration completed")
}
