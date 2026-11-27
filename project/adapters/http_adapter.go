package adapters

import (
	"errors"
	"strconv"

	"go_talent/auth"
	"go_talent/project/core"

	"github.com/gofiber/fiber/v3"
)

type HttpProjectHandler struct {
	service core.ProjectService
}

func NewHttpProjectHandler(service core.ProjectService) *HttpProjectHandler {
	return &HttpProjectHandler{service: service}
}

func actorFrom(c fiber.Ctx) core.Actor {
	return core.Actor{UserID: auth.CurrentUserID(c), RoleID: auth.CurrentRoleID(c)}
}

// parseUint รับเฉพาะ 1..MaxInt64 (ช่วงของ bigint)
func parseUint(v string) (uint, bool) {
	id, err := strconv.ParseUint(v, 10, 63)
	return uint(id), err == nil && id > 0
}

func detail(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(fiber.Map{"detail": msg})
}

func writeError(c fiber.Ctx, err error) error {
	var vErr *core.ValidationError
	switch {
	case errors.As(err, &vErr):
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error":  "Validation failed",
			"fields": vErr.Fields,
		})
	case errors.Is(err, core.ErrProjectNotFound), errors.Is(err, core.ErrAssignmentNotFound):
		return detail(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, core.ErrForbidden):
		return detail(c, fiber.StatusForbidden, err.Error())
	case errors.Is(err, core.ErrProjectCompleted), errors.Is(err, core.ErrHasAssignments),
		errors.Is(err, core.ErrAlreadyInvited), errors.Is(err, core.ErrAssignmentClosed):
		return detail(c, fiber.StatusConflict, err.Error())
	default:
		return detail(c, fiber.StatusInternalServerError, "Something went wrong")
	}
}

func respond(c fiber.Ctx, status int, data any, err error) error {
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(status).JSON(data)
}

// withID ตรวจ :id ก่อนเรียก handler
func withID(next func(c fiber.Ctx, id uint) error) fiber.Handler {
	return func(c fiber.Ctx) error {
		id, ok := parseUint(c.Params("id"))
		if !ok {
			return detail(c, fiber.StatusBadRequest, "Invalid ID")
		}
		return next(c, id)
	}
}

const invalidBody = "Invalid request body"

func (h *HttpProjectHandler) List(c fiber.Ctx) error {
	items, err := h.service.List(core.ProjectFilter{
		Status: c.Query("status"), Priority: c.Query("priority"), Search: c.Query("search"),
	})
	return respond(c, fiber.StatusOK, items, err)
}

func (h *HttpProjectHandler) Get(c fiber.Ctx, id uint) error {
	p, err := h.service.Get(id)
	return respond(c, fiber.StatusOK, p, err)
}

func (h *HttpProjectHandler) Create(c fiber.Ctx) error {
	var input core.ProjectInput
	if err := c.Bind().Body(&input); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	p, err := h.service.Create(actorFrom(c), input)
	return respond(c, fiber.StatusCreated, p, err)
}

func (h *HttpProjectHandler) Update(c fiber.Ctx, id uint) error {
	var input core.ProjectInput
	if err := c.Bind().Body(&input); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	p, err := h.service.Update(actorFrom(c), id, input)
	return respond(c, fiber.StatusOK, p, err)
}

func (h *HttpProjectHandler) Delete(c fiber.Ctx, id uint) error {
	if err := h.service.Delete(actorFrom(c), id); err != nil {
		return writeError(c, err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *HttpProjectHandler) End(c fiber.Ctx, id uint) error {
	p, err := h.service.End(actorFrom(c), id)
	return respond(c, fiber.StatusOK, p, err)
}

func (h *HttpProjectHandler) ListAssignments(c fiber.Ctx) error {
	filter := core.AssignmentFilter{Status: c.Query("status")}
	for name, target := range map[string]**uint{"project_id": &filter.ProjectID, "user_id": &filter.UserID} {
		v := c.Query(name)
		if v == "" {
			continue
		}
		id, ok := parseUint(v)
		if !ok {
			return writeError(c, &core.ValidationError{Fields: map[string]string{name: name + " must be a positive integer"}})
		}
		*target = &id
	}
	items, err := h.service.ListAssignments(actorFrom(c), filter)
	return respond(c, fiber.StatusOK, items, err)
}

func (h *HttpProjectHandler) Invite(c fiber.Ctx, id uint) error {
	var body core.InviteBody
	if err := c.Bind().Body(&body); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	items, err := h.service.Invite(actorFrom(c), id, body.Invites)
	return respond(c, fiber.StatusCreated, items, err)
}

func (h *HttpProjectHandler) Respond(c fiber.Ctx, id uint) error {
	var input core.RespondInput
	if err := c.Bind().Body(&input); err != nil {
		return detail(c, fiber.StatusBadRequest, invalidBody)
	}
	a, err := h.service.Respond(actorFrom(c), id, input)
	return respond(c, fiber.StatusOK, a, err)
}
