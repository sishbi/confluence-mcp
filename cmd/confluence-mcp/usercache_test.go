package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

func TestUserCache(t *testing.T) {
	const (
		siteURL = "https://example.atlassian.net"
		email   = "me@example.com"
	)
	user := &confluence.User{AccountID: "acc-1", DisplayName: "Test User"}

	tests := []struct {
		name      string
		readURL   string
		readEmail string
		corrupt   bool
		skipSave  bool
		want      *confluence.User
	}{
		{name: "same site and email returns the saved user", readURL: siteURL, readEmail: email, want: user},
		{name: "different site returns nil", readURL: "https://other.atlassian.net", readEmail: email},
		{name: "different email returns nil", readURL: siteURL, readEmail: "other@example.com"},
		{name: "missing file returns nil", readURL: siteURL, readEmail: email, skipSave: true},
		{name: "corrupt file returns nil", readURL: siteURL, readEmail: email, corrupt: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "nested", "cache")
			if !tt.skipSave {
				require.NoError(t, saveCachedUser(dir, siteURL, email, user))
			}
			if tt.corrupt {
				require.NoError(t, os.WriteFile(filepath.Join(dir, userCacheFile), []byte("{not json"), 0o600))
			}

			got := loadCachedUser(dir, tt.readURL, tt.readEmail)

			if tt.want == nil {
				assert.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			assert.Equal(t, tt.want.AccountID, got.AccountID)
			assert.Equal(t, tt.want.DisplayName, got.DisplayName)
		})
	}
}
