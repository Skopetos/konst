package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite" // pure Go SQLite driver, χωρίς cgo
)

type photo struct {
	ID        string `json:"id"`
	Category  string `json:"category"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	ThumbURL  string `json:"thumbUrl"`
	CreatedAt int64  `json:"createdAt"`
}

var errNotFound = errors.New("not found")

type store struct {
	db *sql.DB
}

func openStore(path string) (*store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(wal)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: ένας writer τη φορά, για ένα μικρό site αρκεί

	const schema = `
CREATE TABLE IF NOT EXISTS photos (
	id         TEXT PRIMARY KEY,
	category   TEXT NOT NULL,
	title      TEXT NOT NULL DEFAULT '',
	position   INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &store{db: db}, nil
}

func (s *store) Close() error { return s.db.Close() }

// insert προσθέτει φωτογραφία στο τέλος της σειράς.
func (s *store) insert(ctx context.Context, p photo) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO photos (id, category, title, position, created_at)
VALUES (?, ?, ?, (SELECT COALESCE(MAX(position), 0) + 1 FROM photos), ?)`,
		p.ID, p.Category, p.Title, p.CreatedAt)
	return err
}

func (s *store) list(ctx context.Context) ([]photo, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT id, category, title, created_at FROM photos ORDER BY position, created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []photo{}
	for rows.Next() {
		var p photo
		if err := rows.Scan(&p.ID, &p.Category, &p.Title, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *store) delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM photos WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errNotFound
	}
	return nil
}
