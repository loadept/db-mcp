package engine

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

func init() {
	Register("postgres", &Postgres{})
}

// postgres encapsulates a PostgreSQL database connection.
// It provides methods for connection management and query execution.
type Postgres struct {
	db *sql.DB
}

// Connect establishes a connection to the PostgreSQL database.
// It receives the connection URI as a parameter, configures
// connection pool settings, and validates the connection with a ping.
//
// Parameters:
//   - pgURI: PostgreSQL connection URI string
//
// Returns:
//   - error: Any error encountered during connection establishment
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

// getNow retrieves the current date from the database.
// It executes a simple query to verify database connectivity and
// returns the current date as a string.
//
// Returns:
//   - string: Current database date in string format
//   - error: Any error encountered during query execution
func (s *Postgres) GetNow() (string, error) {
	var now string

	if err := s.db.QueryRow("SELECT CURRENT_DATE::VARCHAR").Scan(&now); err != nil {
		return "", err
	}

	return now, nil
}

// GetDB returns the underlying database connection.
// It provides access to the raw *sql.DB for query execution.
//
// Returns:
//   - *sql.DB: The database connection pool
func (s *Postgres) GetDB() *sql.DB {
	return s.db
}

// Close closes the database connection.
// It should be called when the application is shutting down to properly
// release database resources.
//
// Returns:
//   - error: Any error encountered during connection closure
func (s *Postgres) Close() error {
	return s.db.Close()
}
