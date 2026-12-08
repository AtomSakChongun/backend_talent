package adapters

import "github.com/gofiber/fiber/v3"

// สิทธิ์ตาม role และสถานะโปรเจกต์ตรวจใน service
func (h *HttpDocumentHandler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	router.Get("/projects/:id/documents", requireAuth, withID(h.List))
	router.Post("/projects/:id/documents", requireAuth, withID(h.StartUpload))
	router.Post("/projects/:id/folders", requireAuth, withID(h.CreateFolder))

	router.Post("/documents/:id/complete", requireAuth, withID(h.Complete))
	router.Patch("/documents/:id", requireAuth, withID(h.Update))
	router.Delete("/documents/:id", requireAuth, withID(h.Delete))
	router.Get("/documents/:id/url", requireAuth, withID(h.URL))

	router.Patch("/folders/:id", requireAuth, withID(h.RenameFolder))
	router.Delete("/folders/:id", requireAuth, withID(h.DeleteFolder))
}
