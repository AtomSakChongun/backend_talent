package adapters

import "github.com/gofiber/fiber/v3"

// สิทธิ์ตาม role ตรวจใน service
func (h *HttpProjectHandler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	projects := router.Group("/projects", requireAuth)
	projects.Get("/", h.List)
	projects.Post("/", h.Create)
	projects.Get("/:id", withID(h.Get))
	projects.Put("/:id", withID(h.Update))
	projects.Delete("/:id", withID(h.Delete))
	projects.Post("/:id/end", withID(h.End))
	projects.Post("/:id/assignments", withID(h.Invite))

	assignments := router.Group("/assignments", requireAuth)
	assignments.Get("/", h.ListAssignments)
	assignments.Put("/:id", withID(h.Respond))
}
