package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

type JSONRepository[T any] struct {
	db    *DB
	table string
}

func NewJSONRepository[T any](db *DB, table string) *JSONRepository[T] {
	return &JSONRepository[T]{db: db, table: table}
}
func (r *JSONRepository[T]) Get(ctx context.Context, id string) (T, error) {
	var zero T
	var payload []byte
	query := fmt.Sprintf("SELECT payload FROM %s WHERE id=$1", r.table)
	if err := r.db.q(ctx).QueryRow(ctx, query, id).Scan(&payload); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return zero, ErrNotFound
		}
		return zero, err
	}
	if err := json.Unmarshal(payload, &zero); err != nil {
		return zero, err
	}
	return zero, nil
}
func (r *JSONRepository[T]) Save(ctx context.Context, id string, value T, version, expected int64) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if expected == 0 {
		query := fmt.Sprintf("INSERT INTO %s(id,version,payload) VALUES($1,$2,$3)", r.table)
		_, err = r.db.q(ctx).Exec(ctx, query, id, version, payload)
		return err
	}
	query := fmt.Sprintf("UPDATE %s SET version=$2,payload=$3,updated_at=now() WHERE id=$1 AND version=$4", r.table)
	tag, err := r.db.q(ctx).Exec(ctx, query, id, version, payload, expected)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("optimistic version conflict")
	}
	return nil
}
