package database

// ReadingProgress represents a single book reading position (one-based), completion flag and Unix update timestamp.
type ReadingProgress struct {
	BookID      string `json:"bookId"`
	CurrentPage int    `json:"currentPage"`
	Completed   bool   `json:"completed"`
	UpdatedAt   int64  `json:"updatedAt"`
}
