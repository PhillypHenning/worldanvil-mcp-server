# World Anvil MCP Server

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/go-%3E%3D1.23-brightgreen)](https://golang.org/)
[![MCP SDK](https://img.shields.io/badge/MCP%20SDK-Go-blue)](https://github.com/modelcontextprotocol/go-sdk)

A Model Context Protocol (MCP) server written in Go that provides tools for interacting with [World Anvil's](https://www.worldanvil.com) campaign management platform. This server enables AI assistants like Claude to search and retrieve campaign data, NPCs, locations, items, and other worldbuilding content from your World Anvil worlds.

## Features

- **Search Articles**: Search for articles by title or content across your World Anvil world
- **Get Article by ID**: Retrieve specific articles by their unique identifier
- **List Articles by Category**: Browse articles filtered by category (creatures, locations, npcs, etc.)
- **Get Article Details**: Fetch complete article information including content and metadata

## Prerequisites

- Go 1.23 or higher
- A [World Anvil](https://www.worldanvil.com) account with API access
- World Anvil API key and application key (see below)

## Quick Start

```bash
# Clone the repository
git clone https://github.com/yourusername/worldanvil-mcp-server.git
cd worldanvil-mcp-server

# Install dependencies
go mod download

# Copy environment template and configure
cp .env.example .env
# Edit .env with your World Anvil credentials

# Build the project
make build
# Or: go build -o worldanvil-mcp-server main.go
```

## Configuration

1. Copy `.env.example` to `.env`:
```bash
cp .env.example .env
```

2. Add your World Anvil API credentials to `.env`:
```env
# Get your API key from: https://www.worldanvil.com/api/auth/key
WORLD_ANVIL_API_KEY=your_api_key_here

# Your World Anvil world ID (found in URL: worldanvil.com/w/YOUR_WORLD_ID)
WORLD_ANVIL_WORLD_ID=your_world_id

# Application key (required for Boromir API v2)
# Apply at: https://docs.google.com/forms/d/e/1FAIpQLSduBh_rzrFwl4dM8lLVGtnfGwVf5FKm0sJv0KtM-pCMJY77RA/viewform
WORLD_ANVIL_APPLICATION_KEY=your_application_key_here

# API URL (uses Boromir v2 API)
WORLD_ANVIL_API_URL=https://www.worldanvil.com/api/external/boromir
```

### Getting Your API Key

1. Log in to [World Anvil](https://www.worldanvil.com)
2. Go to your Account Settings
3. Navigate to the API section
4. Generate a new API key if you don't have one
5. Copy the key to your `.env` file

### Finding Your World ID

Your World ID can be found in the URL when viewing your world:
`https://www.worldanvil.com/w/[YOUR_WORLD_ID]`

## Usage

### Running Locally

The server supports two transport modes:

**HTTP mode** (recommended - easiest for Docker/containers):
```bash
# Run on localhost
./worldanvil-mcp-server -http :8080

# Or in development
go run main.go -http localhost:8080

# Test the server
curl http://localhost:8080

# Or with Docker
docker-compose up -d
```

**Stdio mode** (for VS Code/Claude Desktop native integration):
```bash
./worldanvil-mcp-server
# Or: make run
```

### Using with MCP Clients

#### Option 1: HTTP Mode (Docker/Containerized)

Start the server:
```bash
docker-compose up -d
# Server runs on http://localhost:8080
```

Configure your MCP client:
```json
{
  "mcpServers": {
    "worldanvil": {
      "url": "http://localhost:8080"
    }
  }
}
```

#### Option 2: Stdio Mode (Claude Desktop/VS Code)

Add to your Claude Desktop configuration (`~/Library/Application Support/Claude/claude_desktop_config.json` on macOS):

```json
{
  "mcpServers": {
    "worldanvil": {
      "command": "/absolute/path/to/worldanvil-mcp-server"
    }
  }
}
```

For VS Code, see [.vscode/mcp.json](.vscode/mcp.json) for an example configuration.

## Available Tools

### `search_articles`
Search for articles by title or content.

**Parameters:**
- `query` (string, required): Search term to look for
- `limit` (number, optional): Maximum number of results (default: 10)

**Example:**
```typescript
{
  "query": "dragon",
  "limit": 5
}
```

### `get_article`
Get a specific article by its ID.

**Parameters:**
- `id` (string, required): The article ID

**Example:**
```typescript
{
  "id": "abc123"
}
```

### `list_articles_by_category`
List articles filtered by category.

**Parameters:**
- `category` (string, required): Category name (e.g., "creature", "location", "npc", "item")
- `limit` (number, optional): Maximum number of results (default: 20)

**Example:**
```typescript
{
  "category": "creature",
  "limit": 10
}
```

### `get_article_details`
Get complete details for an article including full content.

**Parameters:**
- `id` (string, required): The article ID

**Example:**
```typescript
{
  "id": "abc123"
}
```

## API Response Types

The server provides TypeScript types for all World Anvil API responses. See `src/types.ts` for complete type definitions.

## Error Handling

The server handles various error scenarios:
- Missing or invalid API credentials
- Network errors when connecting to World Anvil
- Invalid article IDs or categories
- Rate limiting from World Anvil API

All errors are returned with descriptive messages to help diagnose issues.

## Development

### Project Structure

```
worldanvil-mcp-server/
├── src/
│   ├── index.ts           # Main server entry point
│   ├── worldanvil-api.ts  # World Anvil API client
│   └── types.ts           # TypeScript type definitions
├── build/                 # Compiled JavaScript (generated)
├── .env.example          # Example environment variables
├── package.json
├── tsconfig.json
└── README.md
```

### Building

```bash
npm run build
```

### Development Mode

```bash
npm run dev
```

### Watch Mode

```bash
npm run watch
```

## Troubleshooting

### "API key not configured"
Make sure your `.env` file contains a valid `WORLD_ANVIL_API_KEY`.

### "Failed to connect to World Anvil API"
Check your internet connection and verify the API URL is correct.

### "Article not found"
Verify the article ID exists in your World Anvil world.

## Security Notes

- Never commit your `.env` file or API keys to version control
- The `.gitignore` file is configured to exclude `.env` files
- Store API keys securely and rotate them periodically

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Development
```bash
npm run dev      # Run in development mode
npm run watch    # Watch mode with hot reload
npm run build    # Compile TypeScript
```

## Known Issues

- **Boromir API v2** requires a separate application key (different from user auth token)
- **Cloudflare Protection**: World Anvil's API uses Cloudflare which may block Node.js requests
- The Boromir API is currently in **beta** and subject to change

To get an application key, you need to:
1. Be a World Anvil Guild member (Grandmaster rank or above)
2. Apply via [this form](https://docs.google.com/forms/d/e/1FAIpQLSduBh_rzrFwl4dM8lLVGtnfGwVf5FKm0sJv0KtM-pCMJY77RA/viewform)

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

### Development
```bash
npm run dev      # Run in development mode
npm run watch    # Watch mode with hot reload
npm run build    # Compile TypeScript
```

## Resources

- [World Anvil](https://www.worldanvil.com)
- [World Anvil API Documentation](https://www.worldanvil.com/api/external/boromir/documentation)
- [Model Context Protocol](https://modelcontextprotocol.io)
- [MCP TypeScript SDK](https://github.com/modelcontextprotocol/typescript-sdk)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with the [Model Context Protocol SDK](https://github.com/modelcontextprotocol/typescript-sdk)
- Integrates with [World Anvil's Boromir API](https://www.worldanvil.com/api/external/boromir/documentation)
- Created for the TTRPG and worldbuilding community

- [World Anvil API Documentation](https://www.worldanvil.com/api-docs)
- [Model Context Protocol Documentation](https://modelcontextprotocol.io)
- [MCP TypeScript SDK](https://github.com/modelcontextprotocol/typescript-sdk)
