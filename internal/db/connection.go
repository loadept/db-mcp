package db

import (
	"fmt"
	"log"
	"sync"

	eng "github.com/loadept/db-mcp/v2/internal/db/engine"
)

var (
	onceDB   sync.Once
	instance eng.Engine
)

func NewDatabase(engine, uri string) (eng.Engine, error) {
	var err error

	onceDB.Do(func() {
		instance = eng.GetEngine(engine)
		if instance == nil {
			err = fmt.Errorf("unsupported database type: %s", engine)
			return
		}

		if err = instance.Connect(uri); err == nil {
			var now string

			now, err = instance.GetNow()
			if err == nil {
				log.Printf("connected to %s database, current date %s\n", engine, now)
			}
		}
	})
	return instance, err
}
