package engine

import (
	"database/sql"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func init() {
	Register("mysql", &Mysql{})
}

// Mysql encapsulates a MySQL database connection.
// It provides methods for connection management and query execution.
type Mysql struct {
	db *sql.DB
}

// Connect establishes a connection to the MySQL database.
// It receives the connection URI as a parameter, configures
// connection pool settings, and validates the connection with a ping.
//
// Parameters:
//   - mysqlURI: MySQL connection URI string
//
// Returns:
//   - error: Any error encountered during connection establishment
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

// getNow retrieves the current date from the database.
// It executes a simple query to verify database connectivity and
// returns the current date as a string.
//
// Returns:
//   - string: Current database date in string format
//   - error: Any error encountered during query execution
func (s *Mysql) GetNow() (string, error) {
	var now string

	if err := s.db.QueryRow("SELECT CURRENT_DATE()").Scan(&now); err != nil {
		return "", err
	}

	return now, nil
}

// GetDB returns the underlying database connection.
// It provides access to the raw *sql.DB for query execution.
//
// Returns:
//   - *sql.DB: The database connection pool
func (m *Mysql) GetDB() *sql.DB {
	return m.db
}

// Close closes the database connection.
// It should be called when the application is shutting down to properly
// release database resources.
//
// Returns:
//   - error: Any error encountered during connection closure
func (m *Mysql) Close() error {
	return m.db.Close()
}
