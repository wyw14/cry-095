package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-095/internal/domain/schedule"
)

type Schedules struct{ db *DB }

func NewSchedules(db *DB) *Schedules { return &Schedules{db: db} }
func (r *Schedules) Save(ctx context.Context, l schedule.Lock) error {
	payload, err := json.Marshal(l)
	if err != nil {
		return err
	}
	_, err = r.db.q(ctx).Exec(ctx, `INSERT INTO schedule_locks(id,agreement_id,venue_id,band_id,starts_at,ends_at,agreement_version,state,version,payload) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(id) DO UPDATE SET state=excluded.state,version=excluded.version,payload=excluded.payload,updated_at=now() WHERE schedule_locks.version<excluded.version`, l.ID, l.AgreementID, l.VenueID, l.BandID, l.Slot.Start, l.Slot.End, l.AgreementVersion, l.State, l.Version, payload)
	return err
}
func (r *Schedules) ActiveForVenue(ctx context.Context, id string) ([]schedule.Lock, error) {
	return r.list(ctx, "venue_id", id)
}
func (r *Schedules) ActiveForBand(ctx context.Context, id string) ([]schedule.Lock, error) {
	return r.list(ctx, "band_id", id)
}
func (r *Schedules) list(ctx context.Context, column, id string) ([]schedule.Lock, error) {
	query := "SELECT payload FROM schedule_locks WHERE " + column + "=$1 AND state='active' FOR SHARE"
	rows, err := r.db.q(ctx).Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []schedule.Lock
	for rows.Next() {
		var payload []byte
		if err = rows.Scan(&payload); err != nil {
			return nil, err
		}
		var item schedule.Lock
		if err = json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
func (r *Schedules) GetByAgreement(ctx context.Context, id string) (schedule.Lock, error) {
	var item schedule.Lock
	var payload []byte
	err := r.db.q(ctx).QueryRow(ctx, "SELECT payload FROM schedule_locks WHERE agreement_id=$1 ORDER BY created_at DESC LIMIT 1 FOR UPDATE", id).Scan(&payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrNotFound
	}
	if err != nil {
		return item, err
	}
	err = json.Unmarshal(payload, &item)
	return item, err
}
