package engine

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

func init() {
	RegisterEngine("postgres", &Postgres{})
}

type Postgres struct {
	db *sql.DB
}

func (s *Postgres) Connect(pgURI string) error {
	db, err := sql.Open("postgres", pgURI)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		return err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	s.db = db
	return nil
}

func (s *Postgres) GetNow() (string, error) {
	var now string

	if err := s.db.QueryRow("SELECT CURRENT_DATE::VARCHAR").Scan(&now); err != nil {
		return "", err
	}

	return now, nil
}

func (s *Postgres) GetDB() *sql.DB {
	return s.db
}

func (s *Postgres) Close() error {
	return s.db.Close()
}
