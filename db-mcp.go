package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/loadept/db-mcp/internal/db"
	"github.com/loadept/db-mcp/internal/tool"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var VERSION = "dev"

var version = flag.Bool("version", false, "Show the application version")

func main() {
	uri := flag.String("u", "", "Database connection URI")
	dbType := flag.String("e", "", "Database engine (e.g., postgres, mysql)")
	flag.Parse()

	if *version {
		fmt.Printf("db-mcp version - %s\n", VERSION)
		os.Exit(0)
	}
	if *uri == "" || *dbType == "" {
		fmt.Fprintln(os.Stderr, "Usage: db-mcp -u <database-uri> -e <engine> [-version]")
		fmt.Fprintln(os.Stderr, "Engines: postgres, mysql")
		os.Exit(1)
	}

	conn, err := db.NewDatabase(*dbType, *uri)
	fatalIfErr(err)

	defer func() {
		fatalIfErr(conn.Close())
	}()

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "Multi database MCP",
			Version: VERSION,
		},
		nil,
	)

	mcpTool := tool.NewTool(conn.GetDB(), *dbType)
	addTool(server, mcpTool.ExecuteQuery)

	log.Println("MCP server is running...")
	fatalIfErr(server.Run(context.Background(), &mcp.StdioTransport{}))
}

func fatalIfErr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

type mcpHandler[In, Out any] func() (*mcp.Tool, mcp.ToolHandlerFor[In, Out])

func addTool[In, Out any](server *mcp.Server, tool mcpHandler[In, Out]) {
	metadata, handler := tool()
	mcp.AddTool(server, metadata, handler)
}
