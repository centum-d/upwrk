package pagination

import (
	"database/sql"
	"fmt"
)

type Pagination struct {
	Page       int `json:"page"`
	PerPage    int `json:"perPage"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

func (p *Pagination) Pagination(db *sql.DB, table string, limit, page int) *Pagination {
	var (
		pagination = Pagination{}
		count      int
	)

	// Count all record
	sqlTable := fmt.Sprintf("SELECT count(id) FROM %s", table)

	err := db.QueryRow(sqlTable).Scan(&count) // sqlvet: ignore
	if err != nil {
		return nil
	}

	total := count / limit

	pagination.TotalItems = count

	// Calculator Total Pages
	if (count % limit) == 0 {
		pagination.TotalPages = total
	} else {
		pagination.TotalPages = total + 1
	}

	// Set current/record per page meta data
	pagination.Page = page
	pagination.PerPage = limit

	return &pagination
}
