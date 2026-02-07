# Contributing to World Anvil MCP Server

Thank you for your interest in contributing! This document provides guidelines for contributing to this project.

## Getting Started

1. **Fork the repository** and clone your fork
2. **Install dependencies**: `npm install`
3. **Set up environment**: Copy `.env.example` to `.env` and add your World Anvil credentials
4. **Build the project**: `npm run build`
5. **Test your changes**: `npm run dev`

## Development Workflow

### Prerequisites
- Go 1.23 or higher
- A World Anvil account with API access
- World Anvil API key and application key (see [SETUP.md](SETUP.md))

### Running in Development
```bash
make run          # Run directly with go run
make build        # Build binary
make test         # Run tests
make fmt          # Format code
```

### Project Structure
```
main.go               # Main entry point
internal/
  ├── config/        # Configuration management
  ├── worldanvil/    # World Anvil API client
  └── tools/         # MCP tool implementations
```

## Making Changes
Follow standard Go formatting (`go fmt`)
- Use meaningful variable and function names
- Add godoc comments for exported functions and types
- Keep functions focused and testablenventions
- Use meaningful variable and function names
- Add JSDoc comments for public APIs

### Commit Messages
Follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:
- `feat:` New features
- `fix:` Bug fixes
- `docs:` Documentation changes
- `refactor:` Code refactoring
- `test:` Test additions or changes
- `chore:` Maintenance tasks

Example: `feat: add support for searching by article category`

### Testing Your Changes
1. Test the MCP server with a client (VS Code, Claude Desktop, etc.)
2. Verify Go code compiles without errors: `go build`
5. Run tests: `make test`
6. Format code: `make fmt`
3. Check error handling with invalid inputs
4. Ensure TypeScript compiles without errors

## Submitting Changes

1. **Create a new branch** for your feature: `git checkout -b feat/your-feature-name`
2. **Make your changes** and commit them with clear messages
3. **Push to your fork**: `git push origin feat/your-feature-name`
4. **Open a Pull Request** with a clear description of your changes

### Pull Request Guidelines
- Provide a clear description of what yomake build`
- Run tests: `make test
- Reference any related issues
- Ensure the code builds successfully: `npm run build`
- Update documentation if needed (README.md, SETUP.md)
- Keep PRs focused on a single feature or fix

## Reporting Issues

### Bug Reports
Include:
- Clear description of the bug
- Steps to reproduce
- Expected vs actual behavior
- Environment details (Node.js version, OS, etc.)
- Error messages or logs

### Feature Requests
Include:
- Clear description of the proposed feature
- Use case and motivation
- Potential implementation approach (optional)

## World Anvil API Notes

- This project uses the **Boromir API (v2.0.0 Beta)**
- API documentation: https://www.worldanvil.com/api/external/boromir/documentation
- Be aware of API rate limits and terms of service
- Test API changes carefully to avoid account issues

## Code of Conduct

- Be respectful and inclusive
- Provide constructive feedback
- Focus on what is best for the community
- Show empathy towards others

## Questions?

If you have questions about contributing, feel free to:
- Open an issue for discussion
- Ask in the pull request comments
- Check existing issues for similar discussions

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
