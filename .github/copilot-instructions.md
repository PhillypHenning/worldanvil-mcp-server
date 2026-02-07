<!-- Use this file to provide workspace-specific custom instructions to Copilot. -->

## Project Overview
World Anvil MCP Server provides Model Context Protocol tools for querying campaign management data from World Anvil. The server enables AI assistants to search and retrieve articles, creatures, locations, NPCs, and other campaign data.

## Architecture
- **Language**: Go 1.23+
- **Protocol**: Model Context Protocol (MCP) v1.0
- **Transport**: stdio (standard input/output)
- **API Client**: Custom World Anvil Boromir API v2 integration with net/http
- **Dependencies**: github.com/modelcontextprotocol/go-sdk, github.com/joho/godotenv

## Project Structure
```
main.go               # Entry point
internal/
  ├── config/        # Configuration management
  ├── worldanvil/    # World Anvil API client
  └── tools/         # MCP tool implementations
```

## Tools Provided
- **search_articles**: Search for articles by title or content
- **get_article**: Get specific article by ID
- **list_articles_by_category**: List articles filtered by category (creature, location, npc, item)
- **get_article_details**: Get full article content including complete text

## Configuration
Environment variables required:
- WORLD_ANVIL_API_KEY: Your World Anvil API key
- WORLD_ANVIL_APPLICATION_KEY: Your World Anvil application key
- WORLD_ANVIL_WORLD_ID: Your World Anvil world identifier
- WORLD_ANVIL_API_URL: API endpoint (defaults to https://www.worldanvil.com/api/external/boromir)

## Build & Run
```bash
make build       # Build binary
make run         # Run directly
make build-all   # Build for all platforms
make test        # Run tests
```

## Usage
The server can be used with:
- VS Code (via .vscode/mcp.json configuration)
- Claude Desktop (via claude_desktop_config.json)
- Any MCP-compatible client supporting stdio transport

## References
- World Anvil Boromir API Documentation: https://www.worldanvil.com/api/external/boromir/documentation
- MCP Go SDK: https://github.com/modelcontextprotocol/go-sdk
- MCP Specification: https://modelcontextprotocol.io
