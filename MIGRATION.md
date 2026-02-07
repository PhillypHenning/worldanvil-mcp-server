# Migration from TypeScript to Go

This project was successfully migrated from TypeScript to Go on February 7, 2026.

## Why Go?

- **Single Binary**: No Node.js runtime required, distribute as one executable
- **Better Performance**: Native Go speed, faster startup, lower memory usage (~10MB vs ~50MB+)
- **Official SDK**: Uses the official Go MCP SDK from modelcontextprotocol/go-sdk
- **Simpler Deployment**: Cross-compile for any platform, no dependencies to install
- **Type Safety**: Compile-time validation with Go's type system

## What Changed

### Before (TypeScript)
```bash
npm install           # Install dependencies
npm run build        # Compile TypeScript
node build/index.js  # Run with Node.js
```

### After (Go)
```bash
go mod download      # Download dependencies
make build          # Build binary
./worldanvil-mcp-server  # Run standalone binary
```

## Structure Comparison

**TypeScript:**
```
src/
  ├── index.ts          # Main server
  ├── worldanvil-api.ts # API client
  └── types.ts          # Type definitions
```

**Go:**
```
main.go               # Entry point
internal/
  ├── config/        # Configuration
  ├── worldanvil/    # API client  
  └── tools/         # MCP tools
```

## Building for Multiple Platforms

```bash
# Build for all platforms at once
make build-all

# Outputs:
# bin/worldanvil-mcp-server-darwin-amd64    (macOS Intel)
# bin/worldanvil-mcp-server-darwin-arm64    (macOS Apple Silicon)
# bin/worldanvil-mcp-server-linux-amd64     (Linux)
# bin/worldanvil-mcp-server-windows-amd64.exe (Windows)
```

## Legacy TypeScript Files

The following TypeScript artifacts remain for reference but are deprecated:
- `package.json` (marked deprecated)
- `src/` directory
- `tsconfig.json`
- `node_modules/` (gitignored)
- `build/` directory (gitignored)

These may be removed in a future release.

## Configuration

Configuration remains identical - same `.env` file format:
```env
WORLD_ANVIL_API_KEY=your_key
WORLD_ANVIL_WORLD_ID=your_world_id
WORLD_ANVIL_APPLICATION_KEY=your_app_key
WORLD_ANVIL_API_URL=https://www.worldanvil.com/api/external/boromir
```

## VS Code Integration Update

**Old:**
```json
{
  "servers": {
    "worldanvil": {
      "command": "node",
      "args": ["build/index.js"]
    }
  }
}
```

**New:**
```json
{
  "servers": {
    "worldanvil": {
      "command": "/absolute/path/to/worldanvil-mcp-server"
    }
  }
}
```

## Functionality

All four original tools remain identical:
- ✅ `search_articles` - Search for articles
- ✅ `get_article` - Get specific article by ID
- ✅ `list_articles_by_category` - List by category
- ✅ `get_article_details` - Get full article details

The API remains the same, only the implementation language changed.
