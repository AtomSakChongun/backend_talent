package http

import (
	"strconv"

	"talent/internal/core/domain"

	"github.com/gofiber/fiber/v3"
)

// pageMeta describes where a list response sits in the full result set.
type pageMeta struct {
	Page       int   `json:"page" example:"1"`
	Limit      int   `json:"limit" example:"20"`
	Total      int64 `json:"total" example:"42"`
	TotalPages int   `json:"total_pages" example:"3"`
} //	@name	PageMeta

func toPageMeta[T any](p domain.Page[T]) pageMeta {
	return pageMeta{
		Page:       p.Page,
		Limit:      p.Limit,
		Total:      p.Total,
		TotalPages: p.TotalPages(),
	}
}

// parsePageRequest reads ?page= and ?limit=. Missing values fall back to the
// domain defaults; non-numeric values are rejected.
func parsePageRequest(c fiber.Ctx) (domain.PageRequest, error) {
	page, err := queryInt(c, "page")
	if err != nil {
		return domain.PageRequest{}, err
	}
	limit, err := queryInt(c, "limit")
	if err != nil {
		return domain.PageRequest{}, err
	}
	return domain.NewPageRequest(page, limit), nil
}

func queryInt(c fiber.Ctx, key string) (int, error) {
	raw := c.Query(key)
	if raw == "" {
		return 0, nil
	}
	return strconv.Atoi(raw)
}
