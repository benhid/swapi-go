package client

// QueryOptions defines parameters for filtering, sorting, and pagination.
type QueryOptions struct {
	Page   int
	Limit  int
	Search string
	SortBy string
	Order  string // "asc" or "desc"
}
