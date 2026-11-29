# cli

## Features
- Robust credential resolution with clear error handling for keyring failures
- Fallback to unauthenticated requests only when explicitly requested or no credentials are configured
- Clear error messages for operational keyring failures (e.g., locked keychain, D-Bus disconnected)

## Usage
```bash
go run main.go <host>
```

## Error Handling
If keyring access fails with an operational error (not "token not found"), the CLI will:
1. Output a descriptive error message to stderr
2. Include the underlying OS/keyring error
3. Exit with a non-zero status code
4. Avoid making unauthenticated API requests