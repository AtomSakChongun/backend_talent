package adapters

import (
	"encoding/json"
	"errors"
	"log"
	"strconv"

	"go_talent/auth"
	"go_talent/document/core"

	"github.com/gofiber/fiber/v3"
)

type HttpDocumentHandler struct {
	service core.DocumentService
}

func NewHttpDocumentHandler(service core.DocumentService) *HttpDocumentHandler {
	return &HttpDocumentHandler{service: service}
}

func actorFrom(c fiber.Ctx) core.Actor {
	return core.Actor{UserID: auth.CurrentUserID(c), RoleID: auth.CurrentRoleID(c)}
}

func detail(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"detail": msg})
}

func writeError(c fiber.Ctx, err error) error {
	var vErr *core.ValidationError
	switch {
	case errors.As(err, &vErr):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "Validation failed", "fields": vErr.Fields})
	case errors.Is(err, core.ErrProjectNotFound), errors.Is(err, core.ErrDocumentNotFound), errors.Is(err, core.ErrFolderNotFound):
		return detail(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, core.ErrForbidden):
		return detail(c, fiber.StatusForbidden, err.Error())
	case errors.Is(err, core.ErrProjectEnded), errors.Is(err, core.ErrUploadMissing):
		return detail(c, fiber.StatusConflict, err.Error())
	default:
		log.Println("documents:", err)
		return detail(c, fiber.StatusInternalServerError, "Something went wrong")
	}
}

func respond(c fiber.Ctx, status int, data any, err error) error {
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(status).JSON(data)
}

// withID ตรวจ :id (1..MaxInt64) ก่อนเรียก handler
func withID(next func(c fiber.Ctx, id uint) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 63)
		if err != nil || id == 0 {
			return detail(c, fiber.StatusBadRequest, "Invalid ID")
		}
		return next(c, uint(id))
	}
}

const invalidBody = "Invalid request body"

func (h *HttpDocumentHandler) List(c fiber.Ctx, projectID uint) error {
	l, err := h.service.List(projectID)
	return respond(c, fiber.StatusOK, l, err)
}

func (h *HttpDocumentHandler) StartUpload(c fiber.Ctx, projectID uint) error {
	var in core.UploadInput
	if err := json.Unmarshal(c.Body(), &in); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	r, err := h.service.StartUpload(actorFrom(c), projectID, in)
	return respond(c, fiber.StatusCreated, r, err)
}

func (h *HttpDocumentHandler) Complete(c fiber.Ctx, id uint) error {
	d, err := h.service.CompleteUpload(actorFrom(c), id)
	return respond(c, fiber.StatusOK, d, err)
}

func (h *HttpDocumentHandler) Update(c fiber.Ctx, id uint) error {
	var raw map[string]json.RawMessage
	var body struct {
		Name     *string `json:"name"`
		Category *string `json:"category"`
		FolderID *uint   `json:"folder_id"`
	}
	if json.Unmarshal(c.Body(), &raw) != nil || json.Unmarshal(c.Body(), &body) != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	_, folderSet := raw["folder_id"] // มี key แต่เป็น null = ย้ายไปชั้นบนสุด
	in := core.DocumentPatch{Name: body.Name, Category: body.Category, FolderID: body.FolderID, FolderSet: folderSet}
	d, err := h.service.UpdateDocument(actorFrom(c), id, in)
	return respond(c, fiber.StatusOK, d, err)
}

func (h *HttpDocumentHandler) Delete(c fiber.Ctx, id uint) error {
	if err := h.service.DeleteDocument(actorFrom(c), id); err != nil {
		return writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *HttpDocumentHandler) URL(c fiber.Ctx, id uint) error {
	u, err := h.service.DocumentURL(id, c.Query("download") == "true")
	return respond(c, fiber.StatusOK, u, err)
}

func (h *HttpDocumentHandler) CreateFolder(c fiber.Ctx, projectID uint) error {
	var in core.FolderInput
	if err := json.Unmarshal(c.Body(), &in); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	f, err := h.service.CreateFolder(actorFrom(c), projectID, in)
	return respond(c, fiber.StatusCreated, f, err)
}

func (h *HttpDocumentHandler) RenameFolder(c fiber.Ctx, id uint) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(c.Body(), &in); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	f, err := h.service.RenameFolder(actorFrom(c), id, in.Name)
	return respond(c, fiber.StatusOK, f, err)
}

func (h *HttpDocumentHandler) DeleteFolder(c fiber.Ctx, id uint) error {
	r, err := h.service.DeleteFolder(actorFrom(c), id)
	return respond(c, fiber.StatusOK, r, err)
}
