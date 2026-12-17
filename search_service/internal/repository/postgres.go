package repository

import (
	"context"
	"database/sql"
	"searching-for-lost-items/search_service/internal/domain"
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

func (r *PostgresRepository) SaveMatch(ctx context.Context, m *domain.Match) error {
	query := `INSERT INTO matches (id, lost_id, found_id, score, status, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.ExecContext(ctx, query, m.ID, m.LostID, m.FoundID, m.Score, m.Status, m.CreatedAt)
	return err
}

func (r *PostgresRepository) GetMatches(ctx context.Context) ([]domain.Match, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, lost_id, found_id, score, status, created_at FROM matches ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []domain.Match
	for rows.Next() {
		var m domain.Match
		if err := rows.Scan(&m.ID, &m.LostID, &m.FoundID, &m.Score, &m.Status, &m.CreatedAt); err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return matches, nil
}
