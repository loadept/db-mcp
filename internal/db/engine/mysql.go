package engine

import (
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func init() {
	RegisterEngine("mysql", &Mysql{})
}

type Mysql struct {
	db *sql.DB
}

func (m *Mysql) Connect(mysqlURI string) error {
	db, err := sql.Open("mysql", mysqlURI)
	if err != nil {
		return err
	}

	if err := db.Ping(); err != nil {
		return err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	m.db = db
	return nil
}

func (s *Mysql) GetNow() (string, error) {
	var now string

	if err := s.db.QueryRow("SELECT CURRENT_DATE()").Scan(&now); err != nil {
		return "", err
	}

	return now, nil
}

func (m *Mysql) GetDB() *sql.DB {
	return m.db
}

func (m *Mysql) Close() error {
	return m.db.Close()
}
