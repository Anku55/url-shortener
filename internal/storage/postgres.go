package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/Anku55/url-shortener/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresStorage(pool *pgxpool.Pool) *PostgresStorage {
	return &PostgresStorage{
		pool: pool,
	}
}

func (p *PostgresStorage) Set(ctx context.Context, shortCode string, originalURL string) error {

	query := `INSERT INTO urls (short_code, original_url)VALUES ($1, $2);`
	_, err := p.pool.Exec(ctx, query, shortCode, originalURL)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrCodeAlreadyExists
		}
		return fmt.Errorf("failed to insert url: %w", err)
	}

	return nil
}
func (p *PostgresStorage) Get(ctx context.Context, shortCode string) (string, error) {
	query := `SELECT original_url
           FROM urls
           WHERE short_code = $1;`

	var originalURL string
	err := p.pool.QueryRow(ctx, query, shortCode).Scan(&originalURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", domain.ErrURLNotFound
		}
		return "", fmt.Errorf("failed to query url: %w", err)
	}

	return originalURL, nil
}
