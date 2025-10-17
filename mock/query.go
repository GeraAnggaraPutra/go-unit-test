package mock

import (
	"context"
	"database/sql"
)

type User struct {
	ID   int
	Name string
}

type Repository interface {
	ReadDetailUserQry(ctx context.Context, id int) (User, error)
}

type repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{DB: db}
}

func (r *repository) ReadDetailUserQry(
	ctx context.Context,
	id int,
) (data User, err error) {
	const stmt = `
		SELECT 
			id, name 
		FROM 
			users 
		WHERE 
			id = $1
	`

	err = r.DB.QueryRow(stmt, id).Scan(
		&data.ID,
		&data.Name,
	)

	return
}
