package db

import (
	"fmt"
	"log"
	"sync"

	_ "github.com/lib/pq"
	"loadept.com/db-mcp/internal/config/db/engine"
)

var (
	onceDB   sync.Once
	instance engine.Engine
)

// NewDatabase creates a new database connection instance.
// It implements the singleton pattern to ensure only one database connection
// is created. The function is safe for concurrent use.
//
// Returns:
//   - engine.Engine: Singleton database engine instance with established connection
//   - error: Any error encountered during connection initialization
func NewDatabase(dbType, dbURI string) (engine.Engine, error) {
	var err error

	onceDB.Do(func() {
		instance = engine.GetEngine(dbType)
		if instance == nil {
			err = fmt.Errorf("unsupported database type: %s", dbType)
			return
		}

		if err = instance.Connect(dbURI); err == nil {
			var now string

			now, err = instance.GetNow()
			if err == nil {
				log.Printf("Connected to %s database, current date %s\n", dbType, now)
			}
		}
	})
	return instance, err
}
