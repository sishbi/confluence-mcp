package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

const (
	userCacheDirName = "confluence-mcp"
	userCacheFile    = "current-user.json"
	userCacheTimeout = 30 * time.Second
)

// cachedUser holds no secret: it lets a server that reads its token lazily
// name the current user in its instructions before the first request.
type cachedUser struct {
	URL         string `json:"url"`
	Email       string `json:"email"`
	AccountID   string `json:"accountId"`
	DisplayName string `json:"displayName"`
}

func userCacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, userCacheDirName), nil
}

// loadCachedUser returns nil unless the file holds a user for this site and email.
func loadCachedUser(dir, siteURL, email string) *confluence.User {
	b, err := os.ReadFile(filepath.Join(dir, userCacheFile))
	if err != nil {
		return nil
	}
	var c cachedUser
	if err := json.Unmarshal(b, &c); err != nil {
		return nil
	}
	if c.URL != siteURL || c.Email != email || c.AccountID == "" {
		return nil
	}
	return &confluence.User{AccountID: c.AccountID, DisplayName: c.DisplayName}
}

func saveCachedUser(dir, siteURL, email string, user *confluence.User) error {
	b, err := json.Marshal(cachedUser{
		URL: siteURL, Email: email, AccountID: user.AccountID, DisplayName: user.DisplayName,
	})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, userCacheFile), b, 0o600)
}
