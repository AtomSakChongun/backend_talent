package adapters

import (
	"go_talent/auth"

	"github.com/gofiber/fiber/v3"
)

// RegisterRoutes ผูก Router ทั้งหมดของ user ไว้ใต้ /users
func (h *HttpUserHandler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	users := router.Group("/users")

	// public
	users.Post("/login", h.Login)

	users.Post("/", requireAuth, auth.RequireRoles(auth.RoleTeamLeader, auth.RoleManager), h.CreateUser)
	users.Get("/", requireAuth, h.GetAllUsers)
	users.Get("/:id", requireAuth, h.GetUserById)
	users.Get("/:id/resume", requireAuth, h.GetResume)
	users.Put("/:id", requireAuth, h.UpdateUser)
}
