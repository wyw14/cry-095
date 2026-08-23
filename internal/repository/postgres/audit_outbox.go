package postgres

import (
	"context"
	"encoding/json"
	"github.com/wyw14/cry-095/internal/domain/audit"
)

type Audits struct{ db *DB }

func NewAudits(db *DB) *Audits { return &Audits{db: db} }
func (r *Audits) Append(ctx context.Context, e audit.Event) error {
	_, err := r.db.q(ctx).Exec(ctx, "INSERT INTO audit_events(id,actor_id,source,action,resource_type,resource_id,before_data,after_data,reason,request_id,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)", e.ID, e.ActorID, e.Source, e.Action, e.ResourceType, e.ResourceID, e.Before, e.After, e.Reason, e.RequestID, e.CreatedAt)
	return err
}

type Outbox struct{ db *DB }

func NewOutbox(db *DB) *Outbox { return &Outbox{db: db} }
func (r *Outbox) Publish(ctx context.Context, topic string, v any) error {
	p, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = r.db.q(ctx).Exec(ctx, "INSERT INTO outbox_messages(topic,payload,available_at) VALUES($1,$2,now())", topic, p)
	return err
}
