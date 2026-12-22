package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sishbi/confluence-mcp/internal/confluence"
	"github.com/sishbi/confluence-mcp/internal/confluencemcp"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	versionFlag := flag.Bool("version", false, "print version information and exit")
	logLevel := flag.String("log-level", "info", "log level: debug, info, warn, error")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("version: %s\ncommit:  %s\ndate:    %s\ngo:      %s\n", version, commit, date, runtime.Version())
		return
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(*logLevel)); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid log level %q: %v\n", *logLevel, err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	}))

	st, err := loadSettings(os.Getenv, runtime.GOOS)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cfg := confluence.Config{
		URL:         st.url,
		Email:       st.email,
		TokenSource: st.tokens,
		TokenType:   st.tokenType,
		MaxRetries:  3,
		BaseDelay:   time.Second,
		Logger:      logger,
	}
	var client *confluence.Client
	if st.lazy() {
		cfg.OnFirstSuccess = func() { cacheCurrentUser(client, st, logger) }
	}
	client, err = confluence.New(cfg)
	if err != nil {
		logger.Error("failed to create confluence client", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	myself, err := currentUser(ctx, client, st)
	if err != nil {
		logger.Error("failed to get current user (check your credentials)", "error", err)
		os.Exit(1)
	}

	s := confluencemcp.NewServer(client, myself, logger)
	if err := s.Run(ctx, &mcp.StdioTransport{}); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}

// currentUser asks Confluence when the token is already known. A lazy token
// must not be read at startup, so the last cached user (or nil) stands in.
func currentUser(ctx context.Context, client *confluence.Client, st settings) (*confluence.User, error) {
	if !st.lazy() {
		return client.GetCurrentUser(ctx)
	}
	dir, err := userCacheDir()
	if err != nil {
		return nil, nil //nolint:nilerr,nilnil // no cache directory means no cached user
	}
	return loadCachedUser(dir, st.url, st.email), nil
}

func cacheCurrentUser(client *confluence.Client, st settings, logger *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), userCacheTimeout)
	defer cancel()

	user, err := client.GetCurrentUser(ctx)
	if err != nil {
		logger.Warn("current user not cached", "error", err)
		return
	}
	dir, err := userCacheDir()
	if err == nil {
		err = saveCachedUser(dir, st.url, st.email, user)
	}
	if err != nil {
		logger.Warn("current user not cached", "error", err)
	}
}
