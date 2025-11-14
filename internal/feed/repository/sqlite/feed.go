package sqlite

import (
	"context"
	"fmt"
	"github.com/georgysavva/scany/v2/sqlscan"
	"github.com/google/uuid"
	"time"
	"upwrk/internal/feed"
	"upwrk/internal/feed/entity"
	"upwrk/pkg/sqlite"
)

type FeedSqliteRepo struct {
	db *sqlite.SQLite
}

func NewFeedRepo(db *sqlite.SQLite) *FeedSqliteRepo {
	return &FeedSqliteRepo{db: db}
}

func (r *FeedSqliteRepo) Create(ctx context.Context, f *entity.Feed) error {
	now := time.Now().Unix()
	f.ID = (uuid.New()).String()
	f.CreatedAt = now
	f.UpdatedAt = now

	query := `INSERT INTO feeds (id, name, path, user_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query, f.ID, f.Name, f.Path, f.UserID, f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}

	return nil
}

func (r *FeedSqliteRepo) GetByID(ctx context.Context, id string) (*entity.Feed, error) {
	query := `SELECT * FROM feeds WHERE id = ?`

	f := &entity.Feed{}
	err := sqlscan.Get(ctx, r.db, f, query, id)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, feed.ErrFeedNotFound
		}

		return nil, err
	}

	return f, nil
}

func (r *FeedSqliteRepo) Update(ctx context.Context, f *entity.Feed) error {
	f.UpdatedAt = time.Now().Unix()

	query := `UPDATE feeds SET name = ?, path = ?, updated_at = ? WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, f.Name, f.Path, f.UpdatedAt, f.ID)
	if err != nil {
		return fmt.Errorf("failed to update feed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return feed.ErrFeedNotFound
	}

	return nil
}

func (r *FeedSqliteRepo) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM feeds WHERE id = ?`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete feed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return feed.ErrFeedNotFound
	}

	return nil
}

func (r *FeedSqliteRepo) List(ctx context.Context) ([]*entity.Feed, error) {
	query := `SELECT * FROM feeds ORDER BY created_at DESC`

	f := make([]*entity.Feed, 0)
	err := sqlscan.Select(ctx, r.db, &f, query)

	if err != nil {
		return nil, err
	}

	return f, nil
}

func (r *FeedSqliteRepo) ListByUserID(ctx context.Context, id string) ([]*entity.Feed, error) {
	query := `SELECT * FROM feeds WHERE user_id = ? ORDER BY created_at DESC`

	f := make([]*entity.Feed, 0)
	err := sqlscan.Select(ctx, r.db, &f, query, id)

	if err != nil {
		return nil, err
	}

	return f, nil
}
