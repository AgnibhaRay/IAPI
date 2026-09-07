package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/AgnibhaRay/IAPI/internal/domain"
	"github.com/AgnibhaRay/IAPI/internal/index"
)

type ReviewResult struct {
	ID     string `json:"id"`
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason,omitempty"`
}

func (s *Store) ReviewQuote(ctx context.Context, id uuid.UUID, decision, reason, actor string) (ReviewResult, error) {
	to := strings.ToUpper(strings.TrimSpace(decision))
	switch to {
	case "ACCEPT", "ACCEPTED":
		to = domain.StatusAccepted
	case "REJECT", "REJECTED":
		to = domain.StatusRejected
	default:
		return ReviewResult{}, fmt.Errorf("decision must be ACCEPT or REJECT")
	}
	if actor == "" {
		actor = "officer"
	}
	var out ReviewResult
	err := s.InTx(ctx, func(tx pgx.Tx) error {
		var from string
		err := tx.QueryRow(ctx, `SELECT status FROM quotes WHERE id=$1`, id).Scan(&from)
		if err != nil {
			return err
		}
		reasonVal := nullIfEmpty(reason)
		if to == domain.StatusAccepted {
			reasonVal = nil
		}
		_, err = tx.Exec(ctx, `
			UPDATE quotes
			SET status=$2, reject_reason=$3, reviewed_by=$4, reviewed_at=now()
			WHERE id=$1`, id, to, reasonVal, actor)
		if err != nil {
			return err
		}
		out = ReviewResult{ID: id.String(), From: from, To: to, Reason: reason}
		return AuditTx(ctx, tx, actor, "QUOTE_STATUS", "quotes", id, map[string]any{
			"from": from, "to": to, "reason": reason,
		})
	})
	return out, err
}

func nullIfEmpty(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (s *Store) RecompileDate(ctx context.Context, sampleID uuid.UUID, weightYear int, date, base time.Time, carryDays int, actor, notes string) error {
	snap, err := s.LoadSnapshot(ctx, sampleID, weightYear)
	if err != nil {
		return err
	}
	res := index.Compile(snap, date, base, carryDays)
	if notes == "" {
		notes = "officer recompile"
	}
	if actor == "" {
		actor = "officer"
	}
	return s.InTx(ctx, func(tx pgx.Tx) error {
		return s.SaveCompileTx(ctx, tx, sampleID, weightYear, domain.FreqDaily, date, res, notes, actor)
	})
}
