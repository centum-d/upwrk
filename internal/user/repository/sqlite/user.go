package sqlite

import (
	"context"
	"fmt"
	"github.com/georgysavva/scany/v2/sqlscan"
	"github.com/google/uuid"
	"time"
	"upwrk/internal/user"
	"upwrk/internal/user/entity"
	"upwrk/pkg/sqlite"
)

type UserSqliteRepo struct {
	db *sqlite.SQLite
}

func NewUserRepo(db *sqlite.SQLite) *UserSqliteRepo {
	return &UserSqliteRepo{db: db}
}

func (r *UserSqliteRepo) Create(ctx context.Context, u *entity.User) error {
	now := time.Now().Unix()
	u.ID = (uuid.New()).String()
	u.CreatedAt = now
	u.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `INSERT INTO users (id, username, password, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, u.ID, u.Username, u.Password, u.CreatedAt, u.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *UserSqliteRepo) Update(ctx context.Context, u *entity.User) error {
	u.UpdatedAt = time.Now().Unix()

	result, err := r.db.ExecContext(ctx, `UPDATE users SET password = ? WHERE id = ?`, u.Password, u.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return user.ErrUserNotFound
	}

	return nil
}

func (r *UserSqliteRepo) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return user.ErrUserNotFound
	}

	return nil
}

func (r *UserSqliteRepo) List(ctx context.Context) ([]*entity.User, error) {
	query := `SELECT * FROM users`

	var users []*entity.User
	err := sqlscan.Select(ctx, r.db, &users, query)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (r *UserSqliteRepo) GetByID(ctx context.Context, id string) (*entity.User, error) {
	query := `SELECT * FROM users WHERE id = ?`

	u := &entity.User{}
	err := sqlscan.Get(ctx, r.db, u, query, id)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, user.ErrUserNotFound
		}

		return nil, err
	}

	return u, nil
}

func (r *UserSqliteRepo) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := `SELECT * FROM users WHERE username = ?`

	u := &entity.User{}
	err := sqlscan.Get(ctx, r.db, u, query, username)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, user.ErrUserNotFound
		}

		return nil, err
	}

	return u, nil
}
