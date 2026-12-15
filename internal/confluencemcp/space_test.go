package confluencemcp

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sishbi/confluence-mcp/internal/confluence"
)

func TestWriteCreate_SpaceIDResolution(t *testing.T) {
	tests := []struct {
		name        string
		spaceID     string
		dryRun      bool
		spaces      []confluence.Space
		spacesErr   error
		wantSpaceID string
		wantLookup  bool
		wantErr     string
	}{
		{
			name:        "numeric id passes through unchanged",
			spaceID:     "123456",
			wantSpaceID: "123456",
		},
		{
			name:        "key resolves to id",
			spaceID:     "DOCS",
			spaces:      []confluence.Space{{ID: "123456", Key: "DOCS"}},
			wantSpaceID: "123456",
			wantLookup:  true,
		},
		{
			name:        "personal space key resolves to id",
			spaceID:     "~jdoe",
			spaces:      []confluence.Space{{ID: "42", Key: "~jdoe"}},
			wantSpaceID: "42",
			wantLookup:  true,
		},
		{
			name:       "unknown key errors naming the key",
			spaceID:    "NOPE",
			wantLookup: true,
			wantErr:    `no space found with key "NOPE"`,
		},
		{
			name:       "lookup failure errors naming the key",
			spaceID:    "DOCS",
			spacesErr:  errors.New("boom"),
			wantLookup: true,
			wantErr:    `resolving space key "DOCS": boom`,
		},
		{
			name:        "dry run resolves key",
			spaceID:     "DOCS",
			dryRun:      true,
			spaces:      []confluence.Space{{ID: "123456", Key: "DOCS"}},
			wantSpaceID: "123456",
			wantLookup:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotKeys []string
			var payload map[string]any
			h := &handlers{client: &mockClient{
				GetSpacesFn: func(_ context.Context, opts *confluence.ListOptions) ([]confluence.Space, string, error) {
					gotKeys = opts.Keys
					return tt.spaces, "", tt.spacesErr
				},
				CreatePageFn: func(_ context.Context, p map[string]any) (*confluence.Page, error) {
					payload = p
					return &confluence.Page{ID: "1", Title: "T"}, nil
				},
			}}

			out, err := h.writeCreate(context.Background(), WriteItem{SpaceID: tt.spaceID, Title: "T"}, tt.dryRun)

			if tt.wantLookup {
				assert.Equal(t, []string{tt.spaceID}, gotKeys)
			} else {
				assert.Nil(t, gotKeys)
			}
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				assert.Nil(t, payload)
				return
			}
			require.NoError(t, err)
			if tt.dryRun {
				assert.Nil(t, payload)
				assert.Contains(t, out, `"spaceId": "`+tt.wantSpaceID+`"`)
				return
			}
			assert.Equal(t, tt.wantSpaceID, payload["spaceId"])
		})
	}
}
