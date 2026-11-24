package adapters

import (
	"errors"
	"strconv"

	"go_talent/auth"
	"go_talent/skill_request/core"

	"github.com/gofiber/fiber/v3"
)

type HttpSkillRequestHandler struct {
	service core.SkillRequestService
}

func NewHttpSkillRequestHandler(service core.SkillRequestService) *HttpSkillRequestHandler {
	return &HttpSkillRequestHandler{service: service}
}

func actorFrom(c fiber.Ctx) core.Actor {
	return core.Actor{UserID: auth.CurrentUserID(c), RoleID: auth.CurrentRoleID(c)}
}

func parseID(c fiber.Ctx) (uint, bool) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func writeError(c fiber.Ctx, err error) error {
	var vErr *core.ValidationError
	switch {
	case errors.As(err, &vErr):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":  "Validation failed",
			"fields": vErr.Fields,
		})
	case errors.Is(err, core.ErrRequestNotFound), errors.Is(err, core.ErrSkillNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, core.ErrForbidden):
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
	case errors.Is(err, core.ErrAlreadyPending), errors.Is(err, core.ErrNotPending):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Something went wrong",
		})
	}
}

func (h *HttpSkillRequestHandler) Create(c fiber.Ctx) error {
	var body core.CreateBody
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if body.Requests != nil {
		items, err := h.service.CreateMany(actorFrom(c), body.Requests)
		if err != nil {
			return writeError(c, err)
		}
		return c.Status(fiber.StatusCreated).JSON(items)
	}

	resp, err := h.service.Create(actorFrom(c), body.CreateInput)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *HttpSkillRequestHandler) List(c fiber.Ctx) error {
	items, err := h.service.List(actorFrom(c), c.Query("status"))
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(items)
}

func (h *HttpSkillRequestHandler) Review(c fiber.Ctx) error {
	id, ok := parseID(c)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request ID"})
	}
	var input core.ReviewInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	resp, err := h.service.Review(actorFrom(c), id, input)
	if err != nil {
		return writeError(c, err)
	}
	return c.JSON(resp)
}

func (h *HttpSkillRequestHandler) Cancel(c fiber.Ctx) error {
	id, ok := parseID(c)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request ID"})
	}
	if err := h.service.Cancel(actorFrom(c), id); err != nil {
		return writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
