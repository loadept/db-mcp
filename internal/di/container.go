package di

import (
	"database/sql"

	"loadept.com/db-mcp/internal/repository"
	"loadept.com/db-mcp/internal/service"
)

// Container holds all application dependencies for dependency injection.
// It provides centralized access to repositories and services, ensuring
// consistent wiring of dependencies throughout the application.
type Container struct {
	// Repository for query execution
	QueryRepository *repository.QueryRepository

	// Service for query execution
	QueryService *service.QueryService
}

// NewContainer creates and initializes a new dependency injection container.
// It wires up all repositories and services with their required dependencies,
// following the dependency injection pattern.
//
// Parameters:
//   - db: Active database connection pool to be used by all repositories
//
// Returns:
//   - *Container: Fully initialized container with all dependencies wired up
func NewContainer(db *sql.DB, engineType string) *Container {
	queryRepo := repository.NewQueryRepository(db, engineType)

	queryService := service.NewQueryService(queryRepo)

	return &Container{
		QueryRepository: queryRepo,
		QueryService:    queryService,
	}
}
