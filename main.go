package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"go_talen/user/adapters"
	"go_talen/user/core"
)

func main() {
	// โหลดค่าจากไฟล์ .env (ถ้ามี) — env ที่ตั้งไว้ในระบบจะมีลำดับความสำคัญสูงกว่า
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system environment")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to the database: ", err)
	}

	// สร้าง/อัปเดตตาราง users ให้ตรงกับ struct core.User
	if err := db.AutoMigrate(&core.User{}); err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	// wiring: repository -> service -> handler
	userRepo := adapters.NewGormUserRepository(db)
	userService := core.NewUserService(userRepo)
	userHandler := adapters.NewHttpUserHandler(userService)

	app := fiber.New()
	app.Post("/users", userHandler.CreateUser)

	port := os.Getenv("APP_PORT")
	log.Fatal(app.Listen(":" + port))
}
