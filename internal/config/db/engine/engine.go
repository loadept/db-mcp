package engine

import (
	"database/sql"
	"sync"
)

var (
	engines = map[string]Engine{}
	mu      sync.Mutex
)

// Engine defines the interface for database engines.
// It includes methods for connecting to the database,
// retrieving the current date, obtaining the database
// instance, and closing the connection.
type Engine interface {
	Connect(uri string) error
	GetNow() (string, error)
	GetDB() *sql.DB
	Close() error
}

func Register(name string, engine Engine) {
	mu.Lock()
	defer mu.Unlock()
	engines[name] = engine
}

func GetEngine(name string) Engine {
	mu.Lock()
	defer mu.Unlock()
	return engines[name]
}
