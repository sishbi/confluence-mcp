package confluence

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testEmail   = "test@example.com"
	testCloudID = "cloud-1"
)

// rotatingTokens hands out the next token each time it is invalidated.
type rotatingTokens struct {
	tokens []string
	next   int
}

func (r *rotatingTokens) Token(context.Context) (string, error) { return r.tokens[r.next], nil }

func (r *rotatingTokens) Invalidate() { r.next++ }

func basicAuth(token string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(testEmail+":"+token))
}

// newSiteServer serves the unauthenticated cloudId lookup and counts the calls.
func newSiteServer(t *testing.T) (srv *httptest.Server, lookups *int) {
	t.Helper()
	lookups = new(int)
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*lookups++
		_, _ = w.Write([]byte(`{"cloudId":"` + testCloudID + `"}`))
	}))
	t.Cleanup(srv.Close)
	return srv, lookups
}

func newAuthTestClient(t *testing.T, cfg Config) *Client {
	t.Helper()
	cfg.Email = testEmail
	cfg.BaseDelay = time.Millisecond
	c, err := New(cfg)
	require.NoError(t, err)
	return c
}

func TestNew_RequiresTokenOrTokenSource(t *testing.T) {
	base := Config{URL: "https://example.atlassian.net", Email: testEmail}

	withToken := base
	withToken.APIToken = "tok"
	_, err := New(withToken)
	require.NoError(t, err)

	withSource := base
	withSource.TokenSource = NewStaticToken("tok")
	_, err = New(withSource)
	require.NoError(t, err)

	_, err = New(base)
	require.Error(t, err)

	badType := withToken
	badType.TokenType = "oauth"
	_, err = New(badType)
	require.Error(t, err)
}

func TestClient_ScopedSendsRequestsToGateway(t *testing.T) {
	site, lookups := newSiteServer(t)

	var gotPaths, gotAuth []string
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPaths = append(gotPaths, r.URL.Path)
		gotAuth = append(gotAuth, r.Header.Get("Authorization"))
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer gateway.Close()

	c := newAuthTestClient(t, Config{
		URL: site.URL, APIToken: "tok", TokenType: TokenTypeScoped, GatewayURL: gateway.URL,
	})

	for range 2 {
		_, _, err := c.GetSpaces(context.Background(), nil)
		require.NoError(t, err)
	}

	wantPath := "/ex/confluence/" + testCloudID + "/wiki/api/v2/spaces"
	assert.Equal(t, []string{wantPath, wantPath}, gotPaths)
	assert.Equal(t, []string{basicAuth("tok"), basicAuth("tok")}, gotAuth)
	assert.Equal(t, 1, *lookups, "the cloudId is looked up once")
	assert.Equal(t, site.URL, c.BaseURL(), "page links keep the site URL")
}

func TestClient_401InvalidatesToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != basicAuth("new") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer srv.Close()

	c := newAuthTestClient(t, Config{URL: srv.URL, TokenSource: &rotatingTokens{tokens: []string{"old", "new"}}})

	_, _, err := c.GetSpaces(context.Background(), nil)
	var apiErr *APIError
	require.ErrorAs(t, err, &apiErr)
	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)

	_, _, err = c.GetSpaces(context.Background(), nil)
	require.NoError(t, err, "the next request fetches the token again")
}

func TestClient_ScopedAuthErrorHasHint(t *testing.T) {
	tests := []struct {
		name      string
		tokenType TokenType
		status    int
		wantHint  bool
	}{
		{"scoped 401", TokenTypeScoped, http.StatusUnauthorized, true},
		{"scoped 403", TokenTypeScoped, http.StatusForbidden, true},
		{"scoped 404", TokenTypeScoped, http.StatusNotFound, false},
		{"classic 403", TokenTypeClassic, http.StatusForbidden, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			site, _ := newSiteServer(t)
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
			}))
			defer api.Close()

			cfg := Config{URL: site.URL, APIToken: "tok", TokenType: tt.tokenType, GatewayURL: api.URL}
			if tt.tokenType == TokenTypeClassic {
				cfg.URL = api.URL
			}
			_, _, err := newAuthTestClient(t, cfg).GetSpaces(context.Background(), nil)

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			if tt.wantHint {
				assert.Contains(t, err.Error(), "scope")
			} else {
				assert.Empty(t, apiErr.Hint)
			}
		})
	}
}

func TestClient_OnFirstSuccessRunsOnce(t *testing.T) {
	failNext := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failNext {
			failNext = false
			w.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer srv.Close()

	called := make(chan struct{}, 10)
	c := newAuthTestClient(t, Config{
		URL: srv.URL, APIToken: "tok",
		OnFirstSuccess: func() { called <- struct{}{} },
	})

	_, _, err := c.GetSpaces(context.Background(), nil)
	require.Error(t, err)
	assert.Empty(t, called, "a failed request is not a success")

	for range 3 {
		_, _, err := c.GetSpaces(context.Background(), nil)
		require.NoError(t, err)
	}

	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("OnFirstSuccess was not called")
	}
	select {
	case <-called:
		t.Fatal("OnFirstSuccess was called more than once")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestClient_TokenNeverLogged(t *testing.T) {
	const secret = "s3cr3t-token-value"

	tests := []struct {
		name   string
		source TokenSource
		status int
	}{
		{"successful request", NewStaticToken(secret), http.StatusOK},
		{"rejected request", NewStaticToken(secret), http.StatusUnauthorized},
		{"failed token command", NewCommandToken("sh", "-c", "echo "+secret+"; exit 1"), http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(`{"results":[]}`))
			}))
			defer srv.Close()

			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			c := newAuthTestClient(t, Config{URL: srv.URL, TokenSource: tt.source, Logger: logger})

			_, _, err := c.GetSpaces(context.Background(), nil)

			output := logs.String() + fmt.Sprint(err)
			assert.NotEmpty(t, logs.String(), "the request is logged")
			assert.NotContains(t, output, secret)
			assert.NotContains(t, output, basicAuth(secret))
		})
	}
}
