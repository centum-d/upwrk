package sqlite

import (
	"context"
	"fmt"
	"github.com/georgysavva/scany/v2/sqlscan"
	"github.com/google/uuid"
	"strings"
	"time"
	"upwrk/internal/filter"
	"upwrk/internal/filter/entity"
	"upwrk/pkg/sqlite"
)

type FilterSqliteRepo struct {
	db *sqlite.SQLite
}

func NewFilterRepo(db *sqlite.SQLite) *FilterSqliteRepo {
	return &FilterSqliteRepo{db: db}
}

func (r *FilterSqliteRepo) Create(ctx context.Context, f *entity.Filter) error {
	now := time.Now().Unix()
	f.ID = (uuid.New()).String()
	f.AndTerms = strings.Trim(strings.TrimSpace(f.AndTerms), ",")
	f.OrTerms = strings.Trim(strings.TrimSpace(f.OrTerms), ",")
	f.ExcludeTerms = strings.Trim(strings.TrimSpace(f.ExcludeTerms), ",")
	f.CreatedAt = now
	f.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `INSERT INTO filters (id, feed_id, name, and_terms, or_terms, exclude_terms, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, f.ID, f.FeedID, f.Name, f.AndTerms, f.OrTerms, f.ExcludeTerms, f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create filter: %w", err)
	}

	return nil
}

func (r *FilterSqliteRepo) Update(ctx context.Context, f *entity.Filter) error {
	f.UpdatedAt = time.Now().Unix()
	f.AndTerms = strings.Trim(strings.TrimSpace(f.AndTerms), ",")
	f.OrTerms = strings.Trim(strings.TrimSpace(f.OrTerms), ",")
	f.ExcludeTerms = strings.Trim(strings.TrimSpace(f.ExcludeTerms), ",")

	result, err := r.db.ExecContext(ctx, `UPDATE filters SET name = ?, and_terms = ?, or_terms = ?, exclude_terms = ? WHERE id = ?`, f.Name, f.AndTerms, f.OrTerms, f.ExcludeTerms, f.ID)
	if err != nil {
		return fmt.Errorf("failed to update filter: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return filter.ErrFilterNotFound
	}

	return nil
}

func (r *FilterSqliteRepo) Delete(ctx context.Context, id string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM filters WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete filter: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return filter.ErrFilterNotFound
	}

	return nil
}

func (r *FilterSqliteRepo) ListByFeedID(ctx context.Context, id string) ([]*entity.Filter, error) {
	query := `SELECT * FROM filters WHERE feed_id = ? ORDER BY created_at DESC`

	f := make([]*entity.Filter, 0)
	err := sqlscan.Select(ctx, r.db, &f, query, id)

	if err != nil {
		return nil, err
	}

	return f, nil
}

func (r *FilterSqliteRepo) GetByID(ctx context.Context, id string) (*entity.Filter, error) {
	query := `SELECT * FROM filters WHERE id = ?`

	f := &entity.Filter{}
	err := sqlscan.Get(ctx, r.db, f, query, id)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, filter.ErrFilterNotFound
		}

		return nil, err
	}

	return f, nil
}
