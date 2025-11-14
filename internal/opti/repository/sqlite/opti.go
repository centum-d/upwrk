package sqlite

import (
	"fmt"
	"upwrk/pkg/sqlite"
)

type OptiSqliteRepo struct {
	db *sqlite.SQLite
}

func NewOptiRepo(db *sqlite.SQLite) *OptiSqliteRepo {
	return &OptiSqliteRepo{db: db}
}

func (r *OptiSqliteRepo) Vacuum() error {
	_, err := r.db.Exec(`VACUUM`)
	if err != nil {
		return fmt.Errorf("failed to vacuum: %w", err)
	}

	return nil
}
