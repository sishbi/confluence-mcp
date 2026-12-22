//go:build smoke

package scripts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

// TestSmoke_Diag_SecondWriteConflictWindow measures how long a second write to
// the same page is refused after a first write. It only reports; it does not
// assert on the timing. Run it with SMOKE_DIAG=1:
//
//	go test -tags smoke -v -timeout 120s -run TestSmoke_Diag ./scripts/
func TestSmoke_Diag_SecondWriteConflictWindow(t *testing.T) {
	pageID := smokePageID()
	if os.Getenv("SMOKE_DIAG") == "" || pageID == "" {
		t.Skip("set SMOKE_DIAG=1 and SMOKE_PAGE_ID to run the diagnostic")
	}
	const (
		cycles   = 3
		interval = 250 * time.Millisecond
		limit    = 10 * time.Second
	)

	env := newLiveEnv(t)
	ctx := context.Background()
	original := snapshotAndRestorePage(t, env, pageID)
	t.Logf("token type: %q", os.Getenv("CONFLUENCE_TOKEN_TYPE"))

	// Each write changes the body. Confluence appears to make no new version
	// for a write that changes nothing, which made the first run meaningless.
	write := func(version int) error {
		body := fmt.Sprintf("%s<p>diag write for version %d</p>", original.Body.Storage.Value, version)
		_, err := env.client.UpdatePage(ctx, pageID, map[string]any{
			"id":      pageID,
			"status":  "current",
			"title":   original.Title,
			"version": map[string]any{"number": version},
			"body": map[string]any{
				"storage": map[string]any{
					"value":          body,
					"representation": "storage",
				},
			},
		})
		return err
	}
	status := func(err error) int {
		var apiErr *confluence.APIError
		if errors.As(err, &apiErr) {
			return apiErr.StatusCode
		}
		return -1
	}

	for cycle := 1; cycle <= cycles; cycle++ {
		current, err := env.client.GetPage(ctx, pageID)
		require.NoError(t, err)
		first := current.Version.Number + 1
		require.NoError(t, write(first), "first write of cycle %d", cycle)
		firstDone := time.Now()

		readBack, err := env.client.GetPage(ctx, pageID)
		require.NoError(t, err)
		t.Logf("cycle %d: first write made version %d; read-back after %s reports version %d",
			cycle, first, time.Since(firstDone).Round(time.Millisecond), readBack.Version.Number)

		attempts := 0
		for {
			attempts++
			started := time.Since(firstDone)
			err := write(first + 1)
			if err == nil {
				t.Logf("cycle %d: second write succeeded on attempt %d, started %s after the first write",
					cycle, attempts, started.Round(time.Millisecond))
				break
			}
			t.Logf("cycle %d: attempt %d at %s refused with status %d",
				cycle, attempts, started.Round(time.Millisecond), status(err))
			if started > limit {
				t.Fatalf("cycle %d: second write still refused after %s: %v", cycle, limit, err)
			}
			time.Sleep(interval)
		}

		// Let the page settle so one cycle does not affect the next.
		time.Sleep(3 * time.Second)
	}
}

// TestSmoke_Diag_MCPUpdateConflictWindow repeats the steps of
// TestSmoke_EditPageRoundTrip (read, update, read, update, all through the MCP
// tools with a Markdown body) and retries the second update until it succeeds.
// It reports each attempt; it does not assert on the timing.
func TestSmoke_Diag_MCPUpdateConflictWindow(t *testing.T) {
	pageID := smokePageID()
	if os.Getenv("SMOKE_DIAG") == "" || pageID == "" {
		t.Skip("set SMOKE_DIAG=1 and SMOKE_PAGE_ID to run the diagnostic")
	}
	const (
		cycles   = 3
		interval = 250 * time.Millisecond
		limit    = 10 * time.Second
		marker   = "\n\n---\n\n*Smoke diagnostic marker, safe to delete.*"
	)

	env := newLiveEnv(t)
	ctx := context.Background()
	original := snapshotAndRestorePage(t, env, pageID)
	t.Logf("token type: %q", os.Getenv("CONFLUENCE_TOKEN_TYPE"))

	call := func(name string, args map[string]any) (string, bool) {
		result, err := env.session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
		require.NoError(t, err)
		return result.Content[0].(*mcp.TextContent).Text, result.IsError
	}
	read := func() (int, string) {
		text, isError := call("confluence_read", map[string]any{"page_ids": []any{pageID}})
		require.False(t, isError, "read failed: %s", text)
		return extractVersion(text), extractPageBody(text)
	}
	update := func(version int, body string) (string, bool) {
		return call("confluence_write", map[string]any{
			"action": "update",
			"items": []any{map[string]any{
				"page_id":        pageID,
				"title":          original.Title,
				"body":           body,
				"version_number": version,
			}},
		})
	}

	for cycle := 1; cycle <= cycles; cycle++ {
		version, body := read()
		text, isError := update(version, body+marker)
		require.False(t, isError, "first update of cycle %d failed: %s", cycle, text)
		firstDone := time.Now()

		updatedVersion, updatedBody := read()
		t.Logf("cycle %d: first update from version %d; read-back after %s reports version %d",
			cycle, version, time.Since(firstDone).Round(time.Millisecond), updatedVersion)

		attempts := 0
		for {
			attempts++
			started := time.Since(firstDone)
			text, isError := update(updatedVersion, updatedBody)
			if !isError {
				t.Logf("cycle %d: second update succeeded on attempt %d, started %s after the first update",
					cycle, attempts, started.Round(time.Millisecond))
				break
			}
			raw, err := env.client.GetPage(ctx, pageID)
			require.NoError(t, err)
			t.Logf("cycle %d: attempt %d at %s refused; page is at version %d; error: %.300s",
				cycle, attempts, started.Round(time.Millisecond), raw.Version.Number, text)
			if started > limit {
				t.Fatalf("cycle %d: second update still refused after %s", cycle, limit)
			}
			time.Sleep(interval)
		}

		time.Sleep(3 * time.Second)
	}
}
