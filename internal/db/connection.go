package db

import (
	"fmt"
	"log"
	"sync"

	"github.com/loadept/db-mcp/internal/db/engine"
)

var (
	onceDB   sync.Once
	instance engine.Engine
)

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
