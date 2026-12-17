package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"searching-for-lost-items/classifieds_service/internal/domain"
	"time"

	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(dbURL string) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}

	// Ожидаем готовности PostgreSQL (до 15 попыток с паузой 2 сек)
	var pingErr error
	for i := 0; i < 15; i++ {
		pingErr = db.Ping()
		if pingErr == nil {
			return &PostgresRepository{db: db}, nil
		}
		time.Sleep(2 * time.Second)
	}

	return nil, pingErr
}

// CreateWithOutbox сохраняет объявление и событие в транзакции (Паттерн Transactional Outbox)
func (r *PostgresRepository) CreateWithOutbox(ctx context.Context, a *domain.Announcement) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	queryItem := `
		INSERT INTO announcements (id, title, description, category, type, location, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err = tx.ExecContext(ctx, queryItem, a.ID, a.Title, a.Description, a.Category, a.Type, a.Location, a.Status, a.CreatedAt)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(a)
	if err != nil {
		return err
	}

	queryOutbox := `
		INSERT INTO outbox_events (event_type, payload, status)
		VALUES ($1, $2, 'NEW')
	`
	_, err = tx.ExecContext(ctx, queryOutbox, "ANNOUNCEMENT_CREATED", payload)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func (r *PostgresRepository) GetByID(ctx context.Context, id string) (*domain.Announcement, error) {
	query := `SELECT id, title, description, category, type, location, status, created_at FROM announcements WHERE id = $1`
	row := r.db.QueryRowContext(ctx, query, id)

	var a domain.Announcement
	err := row.Scan(&a.ID, &a.Title, &a.Description, &a.Category, &a.Type, &a.Location, &a.Status, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *PostgresRepository) GetPendingEvents(ctx context.Context) ([]domain.OutboxEvent, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, event_type, payload, status, created_at FROM outbox_events WHERE status = 'NEW' LIMIT 10`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.OutboxEvent
	for rows.Next() {
		var e domain.OutboxEvent
		if err := rows.Scan(&e.ID, &e.EventType, &e.Payload, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (r *PostgresRepository) MarkEventProcessed(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE outbox_events SET status = 'PROCESSED' WHERE id = $1`, id)
	return err
}
