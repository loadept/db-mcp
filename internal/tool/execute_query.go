package tool

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Tool struct {
	db         *sql.DB
	engineType string
}

func NewTool(db *sql.DB, engineType string) *Tool {
	return &Tool{db: db, engineType: engineType}
}

type ToolInput struct {
	Query string `json:"query" jsonschema:"SQL SELECT query to execute on the database (maximum 50 rows)"`
}

type ToolOutput struct {
	Detail   string           `json:"detail" jsonschema:"Message describing the result of the query execution"`
	RowCount int              `json:"row_count" jsonschema:"Number of rows returned by the query"`
	Results  []map[string]any `json:"results" jsonschema:"Results of the query execution"`
}

func (t *Tool) ExecuteQuery() (
	*mcp.Tool,
	mcp.ToolHandlerFor[ToolInput, ToolOutput],
) {
	metadata := &mcp.Tool{
		Name:        "execute_query",
		Description: "Executes a SELECT query on the configured database",
	}

	handler := func(ctx context.Context, req *mcp.CallToolRequest, input ToolInput) (
		*mcp.CallToolResult,
		ToolOutput,
		error,
	) {
		results, err := t.query(ctx, input.Query)
		if err != nil {
			output := ToolOutput{
				Detail:   fmt.Sprintf("An error occurred while executing the query: %v", err.Error()),
				RowCount: 0,
				Results:  []map[string]any{},
			}
			return nil, output, err
		}

		output := ToolOutput{
			Detail:   "Query executed successfully.",
			RowCount: len(results),
			Results:  results,
		}
		return nil, output, nil
	}

	return metadata, handler
}

func (t *Tool) query(
	ctx context.Context,
	query string,
) ([]map[string]any, error) {
	txOptions := &sql.TxOptions{
		ReadOnly:  true,
		Isolation: sql.LevelReadCommitted,
	}
	if t.engineType == "mssql" {
		txOptions = &sql.TxOptions{}
	}

	tx, err := t.db.BeginTx(ctx, txOptions)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Get column names from the result set
	// return slice of strings e.g. ["id", "name", "age"]
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []map[string]any
	for rows.Next() {
		// Create slices to hold column values and their pointers
		values := make([]any, len(columns))
		valuePointers := make([]any, len(columns))
		for i := range columns {
			// Assign pointer to each value in slice
			valuePointers[i] = &values[i]
		}

		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}

		// Map column values to their respective column names
		rowData := make(map[string]any)
		for i, columnName := range columns {
			val := values[i]
			// Convert byte arrays to strings (this is common for text/varchar columns)
			if b, ok := val.([]byte); ok {
				rowData[columnName] = string(b)
			} else {
				rowData[columnName] = val
			}
		}
		results = append(results, rowData)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if results == nil {
		results = []map[string]any{}
	}
	return results, nil
}
