package repository

import (
	"context"
	"database/sql"

	"github.com/imanuelnickles/amartha-solution/internal/db"
	"github.com/imanuelnickles/amartha-solution/internal/entity"
	"github.com/jmoiron/sqlx"
)

type outboxRepository struct {
	DB db.Querier
}

type OutboxRepository interface {
	InsertOutboxEvents(ctx context.Context, events []entity.OutboxEvent) error
	ClaimPending(ctx context.Context, eventType string, limit int) ([]entity.OutboxEvent, error)
	MarkSent(ctx context.Context, id uint64) error
	MarkFailed(ctx context.Context, id uint64, cause string) error
	WithTx(tx *sqlx.Tx) OutboxRepository
}

func NewOutboxRepository(db *db.DB) OutboxRepository {
	return &outboxRepository{DB: db}
}

func (r *outboxRepository) WithTx(tx *sqlx.Tx) OutboxRepository {
	return &outboxRepository{DB: tx}
}

func (r *outboxRepository) InsertOutboxEvents(ctx context.Context, events []entity.OutboxEvent) error {
	query := `
		INSERT INTO outbox (event_type, investor_id, loan_id, status, created_at)
		VALUES ($1, $2, $3, $4, now())`

	for _, e := range events {
		if _, err := r.DB.ExecContext(ctx, query, e.EventType, e.InvestorID, e.LoanID, e.Status); err != nil {
			return err
		}
	}

	return nil
}

func (r *outboxRepository) ClaimPending(ctx context.Context, eventType string, limit int) ([]entity.OutboxEvent, error) {
	query := `
		UPDATE outbox
		SET status = $1, attempts = attempts + 1
		WHERE id IN (
			SELECT id
			FROM outbox
			WHERE status = $2
			AND event_type = $3
			ORDER BY created_at
			LIMIT $4
		)
		RETURNING id, event_type, investor_id, loan_id, status, attempts, last_error, created_at, sent_at`

	rows, err := r.DB.QueryxContext(ctx, query, entity.OutboxStatusProcessing, entity.OutboxStatusPending, eventType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []entity.OutboxEvent
	for rows.Next() {
		var (
			e         entity.OutboxEvent
			lastError sql.NullString
			sentAt    sql.NullTime
		)
		if err := rows.Scan(
			&e.ID, &e.EventType, &e.InvestorID, &e.LoanID,
			&e.Status, &e.Attempts, &lastError, &e.CreatedAt, &sentAt,
		); err != nil {
			return nil, err
		}
		e.LastError = lastError.String
		e.SentAt = sentAt.Time
		events = append(events, e)
	}

	return events, rows.Err()
}

func (r *outboxRepository) MarkSent(ctx context.Context, id uint64) error {
	query := `UPDATE outbox SET status = $1, sent_at = now() WHERE id = $2`
	_, err := r.DB.ExecContext(ctx, query, entity.OutboxStatusSent, id)
	return err
}

func (r *outboxRepository) MarkFailed(ctx context.Context, id uint64, cause string) error {
	query := `UPDATE outbox SET status = $1, last_error = $2 WHERE id = $3`
	_, err := r.DB.ExecContext(ctx, query, entity.OutboxStatusFailed, cause, id)
	return err
}
