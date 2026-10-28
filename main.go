package main

import (
	"log"

	"talent/database"
	_ "talent/docs"
	httpadapter "talent/internal/adapter/inbound/http"
	"talent/internal/adapter/outbound/postgres"
	"talent/internal/core/service"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
)

// @title			Talent API
// @version		1.0
// @description	Talent management API built with hexagonal architecture.
// @host			localhost:3000
// @BasePath		/
func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// outbound adapters
	userRepository := postgres.NewUserRepository(db)
	projectRepository := postgres.NewProjectRepository(db)

	// core services
	userService := service.NewUserService(userRepository)
	projectService := service.NewProjectService(projectRepository)

	// inbound adapters
	userHandler := httpadapter.NewUserHandler(userService)
	projectHandler := httpadapter.NewProjectHandler(projectService)

	app := fiber.New()
	userHandler.RegisterRoutes(app)
	projectHandler.RegisterRoutes(app)
	app.Get("/swagger/*", swaggo.HandlerDefault)

	log.Fatal(app.Listen(":3000"))
}
