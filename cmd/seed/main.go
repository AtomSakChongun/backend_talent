// คำสั่ง seed โปรเจกต์ตัวอย่าง: go run ./cmd/seed (เขียนลง database ใน .env)
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"go_talent/project/adapters"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database: ", err)
	}
	if err := adapters.Migrate(db); err != nil {
		log.Fatal("Failed to migrate: ", err)
	}
	if err := adapters.Seed(db); err != nil {
		log.Fatal("Failed to seed: ", err)
	}
	log.Println("seed completed")
}
