package entity

type Filter struct {
	ID           string `json:"id" db:"id" validate:"required"`
	CreatedAt    int64  `json:"created_at" db:"created_at" validate:"required"`
	UpdatedAt    int64  `json:"updated_at" db:"updated_at" validate:"required"`
	FeedID       string `json:"feed_id" db:"feed_id" validate:"required"`
	Name         string `json:"name" db:"name" validate:"required"`
	AndTerms     string `json:"and_terms" db:"and_terms"`
	OrTerms      string `json:"or_terms" db:"or_terms"`
	ExcludeTerms string `json:"exclude_terms" db:"exclude_terms"`
}
