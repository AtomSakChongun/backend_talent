package http

import (
	"strconv"
	"time"

	"talent/internal/core/domain"
	"talent/internal/core/port/inbound"

	"github.com/gofiber/fiber/v3"
)

type UserHandler struct {
	service inbound.UserService
}

func NewUserHandler(service inbound.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

func (h *UserHandler) RegisterRoutes(router fiber.Router) {
	router.Post("/users", h.CreateUser)
	router.Get("/users", h.ListUsers)
	router.Get("/users/:id", h.GetUser)
}

// ListUsers godoc
//
//	@Summary		List users
//	@Description	Returns users ordered by id, one page at a time.
//	@Tags			users
//	@Produce		json
//	@Param			page	query		int	false	"Page number (starts at 1)"		default(1)	minimum(1)
//	@Param			limit	query		int	false	"Items per page (max 100)"	default(20)	minimum(1)	maximum(100)
//	@Success		200		{object}	userListResponse
//	@Failure		400		{object}	errorResponse	"page or limit is not a number"
//	@Failure		500		{object}	errorResponse
//	@Router			/users [get]
func (h *UserHandler) ListUsers(c fiber.Ctx) error {
	pageReq, err := parsePageRequest(c)
	if err != nil {
		return writeErrorMessage(c, fiber.StatusBadRequest, "page and limit must be numbers")
	}

	page, err := h.service.GetAllUsers(c.Context(), pageReq)
	if err != nil {
		return writeError(c, err)
	}

	data := make([]userResponse, 0, len(page.Items))
	for _, u := range page.Items {
		data = append(data, toUserResponse(u))
	}
	return c.JSON(userListResponse{Data: data, Meta: toPageMeta(page)})
}

// GetUser godoc
//
//	@Summary	Get a user by id
//	@Tags		users
//	@Produce	json
//	@Param		id	path		int	true	"User id"
//	@Success	200	{object}	userResponse
//	@Failure	400	{object}	errorResponse	"Invalid user id"
//	@Failure	404	{object}	errorResponse	"User not found"
//	@Failure	500	{object}	errorResponse
//	@Router		/users/{id} [get]
func (h *UserHandler) GetUser(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return writeErrorMessage(c, fiber.StatusBadRequest, "Invalid user id")
	}

	user, err := h.service.GetUserById(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}

	return c.JSON(toUserResponse(user))
}

// CreateUser godoc
//
//	@Summary		Create a user
//	@Description	Creates a user and hashes the password. The response never includes the password.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			body	body		createUserRequest	true	"User to create"
//	@Success		201		{object}	userResponse
//	@Failure		400		{object}	errorResponse	"Invalid body or validation failed"
//	@Failure		409		{object}	errorResponse	"Email already exists"
//	@Failure		500		{object}	errorResponse
//	@Router			/users [post]
func (h *UserHandler) CreateUser(c fiber.Ctx) error {
	var req createUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return writeErrorMessage(c, fiber.StatusBadRequest, "Invalid request body")
	}

	user := req.toDomain()
	if err := h.service.CreateUser(c.Context(), user); err != nil {
		return writeError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(toUserResponse(user))
}

// createUserRequest only contains fields a client is allowed to set.
// Id, IsActive, CreatedAt, ... are controlled by the server.
type createUserRequest struct {
	FirstName       string `json:"first_name" example:"Ploy" validate:"required"`
	LastName        string `json:"last_name" example:"Srisuk"`
	Email           string `json:"email" example:"ploy@talent.dev" validate:"required"`
	Password        string `json:"password" example:"s3cretpass" minLength:"8" validate:"required"`
	JobTitle        string `json:"job_title" example:"Backend Developer"`
	RoleId          int    `json:"role_id" example:"1"`
	LevelId         int    `json:"level_id" example:"2"`
	YearExp         int    `json:"year_exp" example:"3"`
	TeamId          int    `json:"team_id" example:"1"`
	DevelopmentGoal string `json:"development_goal" example:"Learn system design"`
} //	@name	CreateUserRequest

func (r createUserRequest) toDomain() *domain.User {
	return &domain.User{
		FirstName:       r.FirstName,
		LastName:        r.LastName,
		Email:           r.Email,
		Password:        r.Password,
		JobTitle:        r.JobTitle,
		RoleId:          r.RoleId,
		LevelId:         r.LevelId,
		YearExp:         r.YearExp,
		TeamId:          r.TeamId,
		DevelopmentGoal: r.DevelopmentGoal,
	}
}

// userResponse never exposes the password hash.
type userResponse struct {
	Id              int       `json:"id" example:"1"`
	FirstName       string    `json:"first_name" example:"Ploy"`
	LastName        string    `json:"last_name" example:"Srisuk"`
	Email           string    `json:"email" example:"ploy@talent.dev"`
	JobTitle        string    `json:"job_title" example:"Backend Developer"`
	Role            string    `json:"role" example:"Employee"`
	LevelId         int       `json:"level_id" example:"2"`
	YearExp         int       `json:"year_exp" example:"3"`
	TeamId          int       `json:"team_id" example:"1"`
	DevelopmentGoal string    `json:"development_goal" example:"Learn system design"`
	IsActive        bool      `json:"is_active" example:"true"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
} //	@name	UserResponse

type userListResponse struct {
	Data []userResponse `json:"data"`
	Meta pageMeta       `json:"meta"`
} //	@name	UserListResponse

func toUserResponse(u *domain.User) userResponse {
	var role string
	if u.Role != nil {
		role = u.Role.Name
	}

	return userResponse{
		Id:              u.Id,
		FirstName:       u.FirstName,
		LastName:        u.LastName,
		Email:           u.Email,
		JobTitle:        u.JobTitle,
		Role:            role,
		LevelId:         u.LevelId,
		YearExp:         u.YearExp,
		TeamId:          u.TeamId,
		DevelopmentGoal: u.DevelopmentGoal,
		IsActive:        u.IsActive,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
	}
}
