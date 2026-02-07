# Security Policy

## Reporting a Vulnerability

If you discover a security vulnerability in this project, please report it responsibly:

1. **DO NOT** open a public issue
2. Email the maintainers with details (check package.json for contact info)
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if you have one)

We will respond within 48 hours and work with you to resolve the issue.

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Security Best Practices

When using this MCP server:

- **Never commit** your `.env` file or API keys to version control
- **Store API keys securely** using environment variables
- **Rotate API keys** periodically
- **Use HTTPS only** for API communications (enforced by World Anvil)
- **Limit API key permissions** to only what's needed
- **Monitor API usage** for unusual activity

## Known Security Considerations

- API keys are stored in environment variables (`.env` file)
- The `.gitignore` is configured to exclude `.env` files
- This server runs locally via stdio transport (not exposed to network)
- World Anvil API uses HTTPS and token-based authentication

## Dependencies

We regularly update dependencies to patch security vulnerabilities. To check for updates:

```bash
npm audit
npm audit fix
```

## Responsible Disclosure

We follow responsible disclosure practices:
- Security issues will be patched as soon as possible
- Users will be notified via GitHub releases and CHANGELOG
- CVEs will be assigned for significant vulnerabilities
