package http

import (
	"strconv"
	"time"

	"talent/internal/core/domain"
	"talent/internal/core/port/inbound"

	"github.com/gofiber/fiber/v3"
)

type ProjectHandler struct {
	service inbound.ProjectService
}

func NewProjectHandler(service inbound.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		service: service,
	}
}

func (h *ProjectHandler) RegisterRoutes(router fiber.Router) {
	router.Post("/projects", h.CreateProject)
	router.Get("/projects/:id", h.GetProject)
}

// CreateProject godoc
//
//	@Summary		Create a project
//	@Description	Creates a project. Status defaults to "planning" when omitted.
//	@Tags			projects
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createProjectRequest	true	"Project to create"
//	@Success		201		{object}	projectResponse
//	@Failure		400		{object}	errorResponse	"Invalid body or validation failed"
//	@Failure		500		{object}	errorResponse
//	@Router			/projects [post]
func (h *ProjectHandler) CreateProject(c fiber.Ctx) error {
	var req createProjectRequest
	if err := c.Bind().Body(&req); err != nil {
		return writeErrorMessage(c, fiber.StatusBadRequest, "Invalid request body")
	}

	project := req.toDomain()
	if err := h.service.CreateProject(c.Context(), project); err != nil {
		return writeError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(toProjectResponse(project))
}

// GetProject godoc
//
//	@Summary	Get a project by id
//	@Tags		projects
//	@Produce	json
//	@Param		id	path		int	true	"Project id"
//	@Success	200	{object}	projectResponse
//	@Failure	400	{object}	errorResponse	"Invalid project id"
//	@Failure	404	{object}	errorResponse	"Project not found"
//	@Failure	500	{object}	errorResponse
//	@Router		/projects/{id} [get]
func (h *ProjectHandler) GetProject(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return writeErrorMessage(c, fiber.StatusBadRequest, "Invalid project id")
	}

	project, err := h.service.GetProject(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(toProjectResponse(project))
}

type createProjectRequest struct {
	Name        string     `json:"name" example:"Talent Platform" validate:"required"`
	Description string     `json:"description" example:"Internal talent management system"`
	Status      string     `json:"status" enums:"planning,in_progress,done" example:"planning"`
	StartDate   *time.Time `json:"start_date" example:"2026-11-01T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" example:"2027-03-31T00:00:00Z"`
} //	@name	CreateProjectRequest

func (r createProjectRequest) toDomain() *domain.Project {
	return &domain.Project{
		Name:        r.Name,
		Description: r.Description,
		Status:      domain.ProjectStatus(r.Status),
		StartDate:   r.StartDate,
		EndDate:     r.EndDate,
	}
}

type projectResponse struct {
	Id          int        `json:"id" example:"7"`
	Name        string     `json:"name" example:"Talent Platform"`
	Description string     `json:"description" example:"Internal talent management system"`
	Status      string     `json:"status" enums:"planning,in_progress,done" example:"planning"`
	StartDate   *time.Time `json:"start_date" example:"2026-11-01T00:00:00Z"`
	EndDate     *time.Time `json:"end_date" example:"2027-03-31T00:00:00Z"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
} //	@name	ProjectResponse

func toProjectResponse(p *domain.Project) projectResponse {
	return projectResponse{
		Id:          p.Id,
		Name:        p.Name,
		Description: p.Description,
		Status:      string(p.Status),
		StartDate:   p.StartDate,
		EndDate:     p.EndDate,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
