package domain

// Pagination defaults and caps.
const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

// PageQuery is the paging input parsed from `?page=X&per_page=Y` query
// parameters. Values are clamped by NormalizePageQuery to sensible ranges,
// so services and repositories can trust them unconditionally.
type PageQuery struct {
	Page    int
	PerPage int
}

// Offset returns the SQL offset for this page (zero-indexed).
func (q PageQuery) Offset() int {
	return (q.Page - 1) * q.PerPage
}

// Limit returns the SQL limit (row count per page).
func (q PageQuery) Limit() int {
	return q.PerPage
}

// NormalizePageQuery clamps invalid or out-of-range values to defaults so
// downstream code never has to worry about negative offsets or unbounded
// LIMIT queries.
func NormalizePageQuery(q PageQuery) PageQuery {
	if q.Page < 1 {
		q.Page = DefaultPage
	}
	if q.PerPage < 1 {
		q.PerPage = DefaultPerPage
	}
	if q.PerPage > MaxPerPage {
		q.PerPage = MaxPerPage
	}
	return q
}

// PageMeta is the meta block returned to the frontend alongside `data`.
// TotalPages is computed from Total and PerPage.
type PageMeta struct {
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalPages int64 `json:"total_pages"`
}

// NewPageMeta computes total_pages from total and per_page (rounded up).
func NewPageMeta(total int64, q PageQuery) PageMeta {
	totalPages := int64(0)
	if q.PerPage > 0 {
		totalPages = (total + int64(q.PerPage) - 1) / int64(q.PerPage)
	}
	return PageMeta{
		Total:      total,
		Page:       q.Page,
		PerPage:    q.PerPage,
		TotalPages: totalPages,
	}
}
