package main

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

// Price — одна строка из data.csv. Цена хранится строкой, чтобы не терять точность.
type Price struct {
	ID         int64
	Name       string
	Category   string
	Price      string
	CreateDate string
}

// Stats — ответ на загрузку данных.
type Stats struct {
	TotalItems      int     `json:"total_items"`
	TotalCategories int     `json:"total_categories"`
	TotalPrice      float64 `json:"total_price"`
}

type Store struct {
	db *sql.DB
}

func NewStore(dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Insert добавляет записи и считает статистику по всей таблице в одной транзакции:
// либо архив загружается целиком, либо не загружается совсем.
func (s *Store) Insert(ctx context.Context, prices []Price) (Stats, error) {
	stats := Stats{TotalItems: len(prices)}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Stats{}, err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO prices (id, name, category, price, create_date) VALUES ($1, $2, $3, $4, $5)`)
	if err != nil {
		return Stats{}, err
	}
	defer stmt.Close()

	for _, p := range prices {
		if _, err := stmt.ExecContext(ctx, p.ID, p.Name, p.Category, p.Price, p.CreateDate); err != nil {
			return Stats{}, err
		}
	}

	err = tx.QueryRowContext(ctx,
		`SELECT COUNT(DISTINCT category), COALESCE(SUM(price), 0) FROM prices`,
	).Scan(&stats.TotalCategories, &stats.TotalPrice)
	if err != nil {
		return Stats{}, err
	}

	return stats, tx.Commit()
}

// All возвращает все записи в порядке их добавления.
func (s *Store) All(ctx context.Context) ([]Price, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, category, price, to_char(create_date, 'YYYY-MM-DD') FROM prices ORDER BY row_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prices []Price
	for rows.Next() {
		var p Price
		if err := rows.Scan(&p.ID, &p.Name, &p.Category, &p.Price, &p.CreateDate); err != nil {
			return nil, err
		}
		prices = append(prices, p)
	}
	return prices, rows.Err()
}
