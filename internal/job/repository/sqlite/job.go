package sqlite

import (
	"context"
	"fmt"
	"github.com/georgysavva/scany/v2/sqlscan"
	"strings"
	"time"
	entity2 "upwrk/internal/filter/entity"
	"upwrk/internal/job"
	"upwrk/internal/job/entity"
	"upwrk/pkg/sqlite"
)

const defaultPeriod = 7200

type JobSqliteRepo struct {
	db *sqlite.SQLite
}

func NewJobRepo(db *sqlite.SQLite) *JobSqliteRepo {
	return &JobSqliteRepo{db: db}
}

func (r *JobSqliteRepo) Create(ctx context.Context, j *entity.Job) error {
	now := time.Now().Unix()
	j.CreatedAt = now
	j.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `INSERT INTO jobs (feed_id, guid, title, link, description, published, read, start, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, j.FeedID, j.GUID, j.Title, j.Link, j.Description, j.Published, j.Read, j.Start, j.CreatedAt, j.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to create job: %w", err)
	}

	return nil
}

func (r *JobSqliteRepo) List(ctx context.Context) ([]*entity.Job, error) {
	query := `SELECT * FROM jobs ORDER BY created_at DESC`

	j := make([]*entity.Job, 0)
	err := sqlscan.Select(ctx, r.db, &j, query)

	if err != nil {
		return nil, err
	}

	return j, nil
}

func (r *JobSqliteRepo) ListByFeedID(ctx context.Context, feedID string) ([]*entity.Job, error) {
	query := `SELECT * FROM jobs WHERE feed_id = ? AND published >= strftime('%s', 'now') - ? ORDER BY published DESC`

	j := make([]*entity.Job, 0)
	err := sqlscan.Select(ctx, r.db, &j, query, feedID, defaultPeriod)

	if err != nil {
		return nil, err
	}

	return j, nil
}

func (r *JobSqliteRepo) GetByID(ctx context.Context, id string) (*entity.Job, error) {
	query := `SELECT * FROM jobs WHERE id = ?`

	j := &entity.Job{}
	err := sqlscan.Get(ctx, r.db, j, query, id)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, job.ErrJobNotFound
		}

		return nil, err
	}

	return j, nil
}

func (r *JobSqliteRepo) GetByGUID(ctx context.Context, GUID string) (*entity.Job, error) {
	query := `SELECT * FROM jobs WHERE guid = ?`

	j := &entity.Job{}
	err := sqlscan.Get(ctx, r.db, j, query, GUID)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, job.ErrJobNotFound
		}

		return nil, err
	}

	return j, nil
}

func (r *JobSqliteRepo) GetByGUIDAndFeedID(ctx context.Context, GUID string, feedID string) (*entity.Job, error) {
	query := `SELECT * FROM jobs WHERE feed_id = ? AND guid = ?`

	j := &entity.Job{}
	err := sqlscan.Get(ctx, r.db, j, query, feedID, GUID)

	if err != nil {
		if sqlscan.NotFound(err) {
			return nil, job.ErrJobNotFound
		}

		return nil, err
	}

	return j, nil
}

func (r *JobSqliteRepo) Update(ctx context.Context, j *entity.Job) error {
	j.UpdatedAt = time.Now().Unix()

	result, err := r.db.ExecContext(ctx, `UPDATE jobs SET feed_id = ?, guid = ?, title = ?, link = ?, description = ?, published = ?, read = ?, start = ? WHERE id = ?`, j.FeedID, j.GUID, j.Title, j.Link, j.Description, j.Published, j.Read, j.Start, j.ID)
	if err != nil {
		return fmt.Errorf("failed to update filter: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return job.ErrJobNotFound
	}

	return nil
}

func (r *JobSqliteRepo) DeleteOld(day int) error {
	_, err := r.db.Exec(`DELETE FROM jobs WHERE created_at < strftime('%s', 'now') - (? * 24 * 60 * 60);`, day)
	if err != nil {
		return fmt.Errorf("failed to delete old jobs: %w", err)
	}

	return nil
}

func (r *JobSqliteRepo) ListByFilter(ctx context.Context, f entity2.Filter) ([]*entity.Job, error) {
	query := `SELECT * FROM jobs WHERE`

	var hasTerms = false

	if f.AndTerms != "" {
		andTerms := f.AndTerms
		andTerms = strings.Replace(andTerms, ", ", ",", -1)
		andTerms = strings.Replace(andTerms, "'", "''", -1)
		//andTerms = strings.Replace(andTerms, ",", " AND ", -1)

		s := strings.Split(andTerms, ",")
		for i, v := range s {
			s[i] = `"` + Escape(v) + `"`
		}

		query += ` ROWID IN (SELECT ROWID FROM jobs_index WHERE description MATCH '` + strings.Join(s, " AND ") + `')`

		hasTerms = true
	}

	if f.OrTerms != "" {
		if f.AndTerms != "" {
			query += ` AND`
		}

		orTerms := f.OrTerms
		orTerms = strings.Replace(orTerms, ", ", ",", -1)
		orTerms = strings.Replace(orTerms, "'", "''", -1)
		//orTerms = strings.Replace(orTerms, ",", " OR ", -1)

		s := strings.Split(orTerms, ",")
		for i, v := range s {
			s[i] = `"` + Escape(v) + `"`
		}

		query += ` ROWID IN (SELECT ROWID FROM jobs_index WHERE description MATCH '` + strings.Join(s, " OR ") + `')`

		hasTerms = true
	}

	if f.ExcludeTerms != "" {
		if f.OrTerms != "" {
			query += ` AND`
		}

		exclude := f.ExcludeTerms
		exclude = strings.Replace(exclude, ", ", ",", -1)
		exclude = strings.Replace(exclude, "'", "''", -1)
		//exclude = strings.Replace(exclude, ",", " OR ", -1)

		s := strings.Split(exclude, ",")
		for i, v := range s {
			s[i] = `"` + Escape(v) + `"`
		}

		query += ` ROWID NOT IN (SELECT ROWID FROM jobs_index WHERE description MATCH '` + strings.Join(s, " OR ") + `')`

		hasTerms = true
	}

	if !hasTerms {
		query += ` feed_id = ? AND published >= strftime('%s', 'now') - ? ORDER BY published DESC`
	} else {
		query += ` AND feed_id = ? AND published >= strftime('%s', 'now') - ? ORDER BY published DESC`
	}

	var jobs []*entity.Job
	err := sqlscan.Select(ctx, r.db, &jobs, query, f.FeedID, defaultPeriod)
	if err != nil {
		return nil, err
	}

	return jobs, nil
}

func Escape(sql string) string {
	dest := make([]byte, 0, 2*len(sql))
	var escape byte
	for i := 0; i < len(sql); i++ {
		c := sql[i]

		escape = 0

		switch c {
		case 0: /* Must be escaped for 'mysql' */
			escape = '0'
			break
		case '\n': /* Must be escaped for logs */
			escape = 'n'
			break
		case '\r':
			escape = 'r'
			break
		case '\\':
			escape = '\\'
			break
		//case '\'':
		//	escape = '\''
		//	break
		case '"': /* Better safe than sorry */
			escape = '"'
			break
		case '\032': //十进制26,八进制32,十六进制1a, /* This gives problems on Win32 */
			escape = 'Z'
		}

		if escape != 0 {
			dest = append(dest, '\\', escape)
		} else {
			dest = append(dest, c)
		}
	}

	return string(dest)
}
