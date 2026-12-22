package main

import (
	"fmt"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

const (
	envURL         = "CONFLUENCE_URL"
	envEmail       = "CONFLUENCE_EMAIL"
	envAPIToken    = "CONFLUENCE_API_TOKEN"
	envAPITokenCmd = "CONFLUENCE_API_TOKEN_CMD"
	envTokenType   = "CONFLUENCE_TOKEN_TYPE"

	goosDarwin = "darwin"
)

type tokenOrigin int

const (
	tokenFromEnv tokenOrigin = iota
	tokenFromCommand
	tokenFromKeychain
)

type settings struct {
	url       string
	email     string
	tokenType confluence.TokenType
	tokens    confluence.TokenSource
	origin    tokenOrigin
}

// lazy reports whether the token is read at the first request, not at startup.
func (s settings) lazy() bool { return s.origin != tokenFromEnv }

// loadSettings uses the first token source that is set: the token variable,
// the command variable, then the macOS Keychain.
func loadSettings(getenv func(string) string, goos string) (settings, error) {
	s := settings{url: getenv(envURL), email: getenv(envEmail)}
	if s.url == "" {
		return settings{}, missingEnv(envURL)
	}
	if s.email == "" {
		return settings{}, missingEnv(envEmail)
	}

	tokenType, err := confluence.ParseTokenType(getenv(envTokenType))
	if err != nil {
		return settings{}, fmt.Errorf("%s: %w", envTokenType, err)
	}
	s.tokenType = tokenType

	token, command := getenv(envAPIToken), getenv(envAPITokenCmd)
	switch {
	case token != "":
		s.origin, s.tokens = tokenFromEnv, confluence.NewStaticToken(token)
	case command != "":
		s.origin, s.tokens = tokenFromCommand, confluence.NewCommandToken("sh", "-c", command)
	case goos == goosDarwin:
		s.origin, s.tokens = tokenFromKeychain, confluence.NewKeychainToken(s.email)
	default:
		return settings{}, fmt.Errorf("%w (or set %s)", missingEnv(envAPIToken), envAPITokenCmd)
	}
	return s, nil
}

func missingEnv(key string) error {
	return fmt.Errorf("required environment variable %s is not set", key)
}
