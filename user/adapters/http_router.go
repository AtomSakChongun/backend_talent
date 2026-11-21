package adapters

import "github.com/gofiber/fiber/v3"

// RegisterRoutes ผูก Router ทั้งหมดของ user ไว้ใต้ /users
func (h *HttpUserHandler) RegisterRoutes(router fiber.Router) {
	users := router.Group("/users")

	users.Post("/", h.CreateUser)
	users.Post("/login", h.Login)
	users.Get("/:id", h.GetUserById)
	users.Put("/:id", h.UpdateUser)
	users.Get("/", h.GetAllUsers)
}
