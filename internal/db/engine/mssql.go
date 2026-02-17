package engine

import (
	"database/sql"
	"time"

	_ "github.com/microsoft/go-mssqldb"
)

func init() {
	RegisterEngine("mssql", &MSSQL{})
}

type MSSQL struct{ db *sql.DB }

func (m *MSSQL) Connect(mssqlURI string) error {
	db, err := sql.Open("mssql", mssqlURI)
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

func (m *MSSQL) GetNow() (string, error) {
	var now string

	if err := m.db.QueryRow("SELECT CONVERT(VARCHAR, GETDATE(), 23)").Scan(&now); err != nil {
		return "", err
	}

	return now, nil
}

func (m *MSSQL) GetDB() *sql.DB {
	return m.db
}

func (m *MSSQL) Close() error {
	return m.db.Close()
}
