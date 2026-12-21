package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

func TestLoadSettings(t *testing.T) {
	const (
		siteURL = "https://example.atlassian.net"
		email   = "me@example.com"
	)
	base := map[string]string{envURL: siteURL, envEmail: email}
	with := func(extra map[string]string) map[string]string {
		env := map[string]string{}
		for k, v := range base {
			env[k] = v
		}
		for k, v := range extra {
			if v == "" {
				delete(env, k)
			} else {
				env[k] = v
			}
		}
		return env
	}

	tests := []struct {
		name       string
		env        map[string]string
		goos       string
		wantOrigin tokenOrigin
		wantLazy   bool
		wantType   confluence.TokenType
		wantErr    string
	}{
		{
			name: "token variable gives the env source, read at startup",
			env:  with(map[string]string{envAPIToken: "tok"}), goos: "linux",
			wantOrigin: tokenFromEnv, wantType: confluence.TokenTypeClassic,
		},
		{
			name: "token variable wins over the command",
			env:  with(map[string]string{envAPIToken: "tok", envAPITokenCmd: "echo tok"}), goos: "darwin",
			wantOrigin: tokenFromEnv, wantType: confluence.TokenTypeClassic,
		},
		{
			name: "command alone gives the command source, read lazily",
			env:  with(map[string]string{envAPITokenCmd: "echo tok"}), goos: "darwin",
			wantOrigin: tokenFromCommand, wantLazy: true, wantType: confluence.TokenTypeClassic,
		},
		{
			name: "no token setting on macOS falls back to the Keychain",
			env:  with(nil), goos: "darwin",
			wantOrigin: tokenFromKeychain, wantLazy: true, wantType: confluence.TokenTypeClassic,
		},
		{
			name: "no token setting on Linux is an error",
			env:  with(nil), goos: "linux", wantErr: envAPIToken,
		},
		{
			name: "scoped token type is accepted",
			env:  with(map[string]string{envAPIToken: "tok", envTokenType: "scoped"}), goos: "linux",
			wantOrigin: tokenFromEnv, wantType: confluence.TokenTypeScoped,
		},
		{
			name: "unknown token type is an error",
			env:  with(map[string]string{envAPIToken: "tok", envTokenType: "oauth"}), goos: "linux",
			wantErr: envTokenType,
		},
		{
			name: "missing URL is an error",
			env:  with(map[string]string{envURL: "", envAPIToken: "tok"}), goos: "linux", wantErr: envURL,
		},
		{
			name: "missing email is an error",
			env:  with(map[string]string{envEmail: "", envAPIToken: "tok"}), goos: "linux", wantErr: envEmail,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := loadSettings(func(k string) string { return tt.env[k] }, tt.goos)

			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, siteURL, got.url)
			assert.Equal(t, email, got.email)
			assert.Equal(t, tt.wantOrigin, got.origin)
			assert.Equal(t, tt.wantLazy, got.lazy())
			assert.Equal(t, tt.wantType, got.tokenType)
			assert.NotNil(t, got.tokens)
		})
	}
}

func TestVersionVars(t *testing.T) {
	assert.Equal(t, "dev", version)
	assert.Equal(t, "none", commit)
	assert.Equal(t, "unknown", date)
}
