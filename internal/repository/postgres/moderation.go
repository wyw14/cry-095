package postgres

import (
	"context"
	"github.com/wyw14/cry-095/internal/domain/moderation"
)

type Reports struct {
	repo *JSONRepository[moderation.Report]
}

func NewReports(db *DB) *Reports {
	return &Reports{repo: NewJSONRepository[moderation.Report](db, "reports")}
}
func (r *Reports) Save(ctx context.Context, v moderation.Report) error {
	return r.repo.Save(ctx, v.ID, v, v.Version, 0)
}
func (r *Reports) Get(ctx context.Context, id string) (moderation.Report, error) {
	return r.repo.Get(ctx, id)
}
