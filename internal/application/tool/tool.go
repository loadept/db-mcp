package tool

import "loadept.com/db-mcp/internal/service"

// Tool aggregates all available MCP tools for database operations.
// It provides query execution tools.
type Tool struct {
	// Tool for executing SQL queries
	ExecuteQuery *ExecuteQuery
}

// LoadTools creates and initializes all available MCP tools.
// It wires up each tool with its required service dependencies.
//
// Parameters:
//   - queryService: Service for executing database queries
//
// Returns:
//   - *Tool: Initialized tool collection with all tools ready to use
func LoadTools(
	queryService *service.QueryService,
) *Tool {
	return &Tool{
		ExecuteQuery: &ExecuteQuery{queryService: queryService},
	}
}
