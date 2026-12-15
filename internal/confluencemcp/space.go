package confluencemcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

// resolveSpaceID accepts a numeric space ID or a space key. The v2 API only
// takes numeric IDs, so a key is looked up and swapped for its ID.
func (h *handlers) resolveSpaceID(ctx context.Context, spaceIDOrKey string) (string, error) {
	if spaceIDOrKey == "" || isAllDigits(spaceIDOrKey) {
		return spaceIDOrKey, nil
	}
	spaces, _, err := h.client.GetSpaces(ctx, &confluence.ListOptions{Keys: []string{spaceIDOrKey}, Limit: 1})
	if err != nil {
		return "", fmt.Errorf("resolving space key %q: %w", spaceIDOrKey, err)
	}
	for _, s := range spaces {
		if strings.EqualFold(s.Key, spaceIDOrKey) {
			return s.ID, nil
		}
	}
	return "", fmt.Errorf("no space found with key %q — use confluence_read resource=spaces to list keys and ids", spaceIDOrKey)
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
