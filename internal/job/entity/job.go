package entity

type Job struct {
	ID          int64  `json:"id" db:"id" validate:"required"`
	CreatedAt   int64  `json:"created_at" db:"created_at" validate:"required"`
	UpdatedAt   int64  `json:"updated_at" db:"updated_at" validate:"required"`
	FeedID      string `json:"feed_id" db:"feed_id" validate:"required"`
	GUID        string `json:"guid" db:"guid" validate:"required"`
	Title       string `json:"title" db:"title" validate:"required"`
	Link        string `json:"link" db:"link" validate:"required"`
	Description string `json:"description" db:"description"`
	//Budget      string `json:"budget" db:"budget"`
	//HourlyRange string `json:"hourly_range" db:"hourly_range"`
	//Category    string `json:"category" db:"category"`
	//Skills      string `json:"skills" db:"skills"`
	//Country     string `json:"country" db:"country"`
	Published string `json:"published" db:"published"`
	Read      bool   `json:"read" db:"read" default:"0"`
	Start     bool   `json:"start" db:"start" default:"0"`
}
