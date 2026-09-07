package store

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type auditExecer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

func (s *Store) Audit(ctx context.Context, actor, action, entity string, entityID uuid.UUID, payload any) error {
	return writeAudit(ctx, s.Pool, actor, action, entity, entityID, payload)
}

func AuditTx(ctx context.Context, tx pgx.Tx, actor, action, entity string, entityID uuid.UUID, payload any) error {
	return writeAudit(ctx, tx, actor, action, entity, entityID, payload)
}

func writeAudit(ctx context.Context, ex auditExecer, actor, action, entity string, entityID uuid.UUID, payload any) error {
	if actor == "" {
		actor = "system"
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		raw = []byte(`{}`)
	}
	var id any
	if entityID != uuid.Nil {
		id = entityID
	}
	_, err = ex.Exec(ctx, `
		INSERT INTO audit_log (actor, action, entity, entity_id, payload)
		VALUES ($1,$2,$3,$4,$5)`, actor, action, entity, id, raw)
	return err
}
