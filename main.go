package main

import (
	"errors"
	"fmt"
	"os"
)

var (
	ErrKeyringFailure = errors.New("keyring operation failed")
	ErrNotFound       = errors.New("token not found")
)

// simulateKeyring retrieves a token from the keyring, returning operational errors
func simulateKeyring(host string) (string, error) {
	// Simulate keyring failure (e.g., locked keychain, D-Bus disconnected)
	return "", ErrKeyringFailure
}

// AuthTokenForHost retrieves an authentication token for the given host
func AuthTokenForHost(host string) (string, error) {
	token, err := simulateKeyring(host)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// Token not found, continue with fallback
			return "", ErrNotFound
		}
		// Operational keyring failure: abort and return error
		return "", fmt.Errorf("failed to retrieve token from keyring: %w", err)
	}
	return token, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <host>\n", os.Args[0])
		os.Exit(1)
	}

	host := os.Args[1]
	token, err := AuthTokenForHost(host)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Authentication token for %s: %s\n", host, token)
}
