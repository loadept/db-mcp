package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"loadept.com/db-mcp/internal/application"
	"loadept.com/db-mcp/internal/application/tool"
	"loadept.com/db-mcp/internal/config"
	"loadept.com/db-mcp/internal/config/db"
	"loadept.com/db-mcp/internal/di"
)

var VERSION = "dev"

var version = flag.Bool("version", false, "Show the application version")

func init() {
	config.LoadEnvs()
}

func main() {
	uri := flag.String("u", "", "Database connection URI")
	dbType := flag.String("e", "", "Database engine (e.g., postgres, mysql)")
	flag.Parse()

	if *version {
		fmt.Printf("db-mcp version - %s\n", VERSION)
		os.Exit(0)
	}
	if *uri == "" || *dbType == "" {
		fmt.Println("Usage: db-mcp -u <database-uri> -e <engine> [-version]")
		fmt.Println("Engines: postgres, mysql")
		os.Exit(1)
	}

	pg, err := db.NewDatabase(*dbType, *uri)
	if err != nil {
		fmt.Println("An error occurred while connecting to the database:", err)
		os.Exit(1)
	}
	defer pg.Close()

	implementation := &mcp.Implementation{
		Name:    "Database MCP",
		Version: VERSION,
	}
	server := mcp.NewServer(implementation, nil)

	containerDependencies := di.NewContainer(pg.GetDB(), *dbType)
	tool := tool.LoadTools(
		containerDependencies.QueryService,
	)

	application.AddTool(server, tool.ExecuteQuery)

	log.Println("MCP server is running...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
