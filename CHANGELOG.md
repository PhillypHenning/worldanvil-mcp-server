# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed
- **BREAKING**: Migrated entire codebase from TypeScript to Go
- Using official Go MCP SDK instead of TypeScript SDK
- Single binary distribution (no Node.js dependency)
- Improved performance and reduced memory footprint

### Added
- Go implementation of World Anvil API client
- Four core tools: search_articles, get_article, list_articles_by_category, get_article_details
- Makefile for convenient build commands
- Cross-platform build support (macOS, Linux, Windows)
- Environment variable configuration with godotenv
- VS Code MCP integration example
- Claude Desktop configuration example
- Comprehensive documentation (README, SETUP, CONTRIBUTING)

### Known Issues
- Boromir API v2 requires application key (separate from user auth token)
- Cloudflare protection may block some API requests from Node.js
- API endpoints still in beta (subject to change)

## [1.0.0] - 2026-02-07

### Added
- Initial release of World Anvil MCP Server
- Support for Model Context Protocol v1.0
- Integration with World Anvil Boromir API (v2.0.0 Beta)
- Documentation and setup guides

[Unreleased]: https://github.com/yourusername/worldanvil-mcp-server/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/yourusername/worldanvil-mcp-server/releases/tag/v1.0.0
