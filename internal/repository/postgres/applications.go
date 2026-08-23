package postgres

import (
	"context"
	"encoding/json"
	"github.com/wyw14/cry-095/internal/domain/applications"
)

type Applications struct {
	repo *JSONRepository[applications.Application]
	db   *DB
}

func NewApplications(db *DB) *Applications {
	return &Applications{repo: NewJSONRepository[applications.Application](db, "applications"), db: db}
}
func (r *Applications) Get(ctx context.Context, id string) (applications.Application, error) {
	return r.repo.Get(ctx, id)
}
func (r *Applications) Save(ctx context.Context, a applications.Application, expected int64) error {
	return r.repo.Save(ctx, a.ID, a, a.Version, expected)
}
func (r *Applications) ListForRequest(ctx context.Context, id string) ([]applications.Application, error) {
	rows, err := r.db.q(ctx).Query(ctx, "SELECT payload FROM applications WHERE request_id=$1 ORDER BY updated_at DESC", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []applications.Application
	for rows.Next() {
		var p []byte
		if err = rows.Scan(&p); err != nil {
			return nil, err
		}
		var a applications.Application
		if err = json.Unmarshal(p, &a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
