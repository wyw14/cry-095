package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-095/internal/domain/reviews"
)

type Reviews struct{ db *DB }

func NewReviews(db *DB) *Reviews { return &Reviews{db: db} }
func (r *Reviews) Exists(ctx context.Context, performance, author string) (bool, error) {
	var value bool
	err := r.db.q(ctx).QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM reviews WHERE performance_id=$1 AND author_id=$2)", performance, author).Scan(&value)
	return value, err
}
func (r *Reviews) Save(ctx context.Context, v reviews.Review) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = r.db.q(ctx).Exec(ctx, "INSERT INTO reviews(id,performance_id,author_id,subject_id,rating,payload) VALUES($1,$2,$3,$4,$5,$6)", v.ID, v.PerformanceID, v.AuthorID, v.SubjectID, v.Rating, payload)
	return err
}
func (r *Reviews) Reputation(ctx context.Context, id string) (reviews.Reputation, error) {
	var rep reviews.Reputation
	var p []byte
	err := r.db.q(ctx).QueryRow(ctx, "SELECT payload FROM reputations WHERE subject_id=$1", id).Scan(&p)
	if errors.Is(err, pgx.ErrNoRows) {
		return reviews.Reputation{SubjectID: id, Score: 50}, nil
	}
	if err != nil {
		return rep, err
	}
	err = json.Unmarshal(p, &rep)
	return rep, err
}
func (r *Reviews) SaveReputation(ctx context.Context, v reviews.Reputation) error {
	p, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = r.db.q(ctx).Exec(ctx, "INSERT INTO reputations(subject_id,score,payload) VALUES($1,$2,$3) ON CONFLICT(subject_id) DO UPDATE SET score=excluded.score,payload=excluded.payload,updated_at=now()", v.SubjectID, v.Score, p)
	return err
}
