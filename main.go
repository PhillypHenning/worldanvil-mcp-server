package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/yourusername/worldanvil-mcp-server/internal/config"
	"github.com/yourusername/worldanvil-mcp-server/internal/tools"
)

var (
	httpAddr = flag.String("http", "", "HTTP address to listen on (e.g., :8080 or localhost:8080). If empty, uses stdio transport.")
	version  = flag.Bool("version", false, "Print version and exit")
)

func main() {
	flag.Parse()

	if *version {
		fmt.Println("World Anvil MCP Server v1.0.0")
		os.Exit(0)
	}

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "worldanvil",
		Version: "1.0.0",
	}, nil)

	// Register tools
	tools.RegisterTools(server, cfg)

	// Run server with selected transport
	if *httpAddr != "" {
		runHTTPServer(server, *httpAddr)
	} else {
		runStdioServer(server)
	}
}

func runHTTPServer(server *mcp.Server, addr string) {
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, nil)

	log.Printf("World Anvil MCP Server starting on http://%s", addr)
	log.Printf("Clients can connect to: http://%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("HTTP server failed: %v", err)
	}
}

func runStdioServer(server *mcp.Server) {
	log.Println("World Anvil MCP Server starting (stdio mode)...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
