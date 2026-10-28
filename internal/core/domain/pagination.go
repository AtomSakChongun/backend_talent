package domain

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// PageRequest asks for one page of a list. Build it with NewPageRequest so
// out-of-range values are normalized.
type PageRequest struct {
	Page  int
	Limit int
}

// NewPageRequest normalizes page and limit: page starts at 1, limit defaults
// to DefaultPageSize and is capped at MaxPageSize.
func NewPageRequest(page, limit int) PageRequest {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = DefaultPageSize
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}
	return PageRequest{Page: page, Limit: limit}
}

func (p PageRequest) Offset() int {
	return (p.Page - 1) * p.Limit
}

// Page is one page of results plus the total number of matching items.
type Page[T any] struct {
	Items []T
	Total int64
	PageRequest
}

func (p Page[T]) TotalPages() int {
	if p.Limit == 0 {
		return 0
	}
	return int((p.Total + int64(p.Limit) - 1) / int64(p.Limit))
}
