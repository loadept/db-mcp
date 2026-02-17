package engine

import (
	"database/sql"
	"sync"
)

var (
	engines = map[string]Engine{}
	mu      sync.Mutex
)

type Engine interface {
	Connect(uri string) error
	GetNow() (string, error)
	GetDB() *sql.DB
	Close() error
}

func RegisterEngine(name string, engine Engine) {
	mu.Lock()
	defer mu.Unlock()
	engines[name] = engine
}

func GetEngine(name string) Engine {
	mu.Lock()
	defer mu.Unlock()
	return engines[name]
}
