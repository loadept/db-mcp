package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"

	"github.com/loadept/db-mcp/v2/internal/db"
	"github.com/loadept/db-mcp/v2/internal/tool"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const usage = `Usage:
db-mcp -u [URI]
db-mcp -version

Options:
    -u, --uri URI     Specifies the URL of the local or remote database.
                      (always in quotation marks.)

db-mcp enables AI models to connect to database servers via connection URIs.
This server enforces read-only access, ensuring the integrity and safety
of your stored data.

Examples:

    # Connect to a Postgres database
    $ db-mcp -u "postgres://user:Password123@localhost:5432/db?sslmode=disable"

    # Connect to a Mysql/MariaDB database
    $ db-mcp -u "root:Password123@tcp(localhost:3306)/mcp_tests"

    # Connect to a SQL Server database
    $ db-mcp -u "sqlserver://sa:Password123@localhost:1433?database=mcp_tests"
`

var VERSION = "dev"

var enginePatterns = []struct {
	engine  string
	pattern *regexp.Regexp
}{
	{"postgres", regexp.MustCompile(`^(postgres|postgresql)://`)},
	{"mysql", regexp.MustCompile(`^(mysql://|[^:]+:[^@]*@tcp\()`)},
	{"mssql", regexp.MustCompile(`^(sqlserver|mssql)://`)},
	// TODO: add sqlite engine {"sqlite", regexp.MustCompile(`^sqlite(3)?://`)},
}

func main() {
	log.SetFlags(0)
	var versionFlag bool
	var uriFlag string

	flag.Usage = func() { fmt.Fprintf(os.Stderr, "%s\n", usage) }

	flag.BoolVar(&versionFlag, "version", false, "print the version")
	flag.StringVar(&uriFlag, "u", "", "database connection URI")
	flag.StringVar(&uriFlag, "uri", "", "database connection URI")
	flag.Parse()

	if versionFlag {
		fmt.Printf("db-mcp version - %s\n", VERSION)
		return
	}
	if uriFlag == "" {
		errorf("the connection URI was not provided")
	}

	engine, err := detectEngine(uriFlag)
	if err != nil {
		errorf("argument error: %v", err)
	}

	conn, err := db.NewDatabase(engine, uriFlag)
	if err != nil {
		errorf("internal error: %v", err)
	}

	defer func() {
		if err := conn.Close(); err != nil {
			errorf("internal error: %v", err)
		}
	}()

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "Multi database MCP",
			Version: VERSION,
		},
		nil,
	)

	mcpTool := tool.NewTool(conn.GetDB(), engine)
	addTool(server, mcpTool.ExecuteQuery)

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		errorf("internal error: %v", err)
	}
}

var ErrEngineNotSupported = errors.New("unsupported engine, verify that the URI is correct or belongs to a supported engine")

func detectEngine(uri string) (string, error) {
	for _, p := range enginePatterns {
		if p.pattern.MatchString(uri) {
			return p.engine, nil
		}
	}
	return "", ErrEngineNotSupported
}

func errorf(format string, v ...any) {
	log.Printf("db-mcp: error: "+format, v...)
	os.Exit(1)
}

type mcpHandler[In, Out any] func() (*mcp.Tool, mcp.ToolHandlerFor[In, Out])

func addTool[In, Out any](server *mcp.Server, tool mcpHandler[In, Out]) {
	metadata, handler := tool()
	mcp.AddTool(server, metadata, handler)
}
