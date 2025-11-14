package entity

type User struct {
	ID        string `json:"id" db:"id"`
	Username  string `json:"username" validate:"required" db:"username"`
	Password  string `json:"password,omitempty" db:"password"`
	CreatedAt int64  `json:"created_at" db:"created_at"`
	UpdatedAt int64  `json:"updated_at" db:"updated_at"`
}
