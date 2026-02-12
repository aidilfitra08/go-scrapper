package storage

import (
	"context"

	"go-scrapper/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemStore struct {
	db *pgxpool.Pool
}

func NewItemStore(db *pgxpool.Pool) *ItemStore {
	return &ItemStore{db: db}
}

func (s *ItemStore) InsertItem(ctx context.Context, item models.Item) error {
	_, err := s.db.Exec(ctx, `
        INSERT INTO items (hash, source, url, title, content, published_at, created_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        ON CONFLICT (hash) DO NOTHING
    `, item.Hash, item.Source, item.URL, item.Title, item.Content, item.PublishedAt, item.CreatedAt)
	return err
}

func (s *ItemStore) ListItems(ctx context.Context, source string, limit, offset int) ([]models.Item, error) {
	rows, err := s.db.Query(ctx, `
        SELECT id, hash, source, url, title, content, published_at, created_at
        FROM items
        WHERE ($1 = '' OR source = $1)
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3
    `, source, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.Item, 0)
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(
			&item.ID,
			&item.Hash,
			&item.Source,
			&item.URL,
			&item.Title,
			&item.Content,
			&item.PublishedAt,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return items, nil
}
