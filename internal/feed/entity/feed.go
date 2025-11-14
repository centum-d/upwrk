package entity

type Feed struct {
	ID        string `json:"id" db:"id" validate:"required"`
	Name      string `json:"name" db:"name" validate:"required"`
	Path      string `json:"path" db:"path"`
	UserID    string `json:"user_id" db:"user_id" validate:"required"`
	CreatedAt int64  `json:"created_at" db:"created_at" validate:"required"`
	UpdatedAt int64  `json:"updated_at" db:"updated_at" validate:"required"`
}
