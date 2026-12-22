package confluence

import "fmt"

const scopedTokenHint = "the scoped API token can be expired or can lack a scope for this endpoint"

// APIError is returned by the client when Confluence responds with a 4xx/5xx
// status that is not retryable at the transport layer. Callers can type-assert
// to read StatusCode and branch on specific conditions such as 409 Conflict.
type APIError struct {
	StatusCode int
	Body       string
	// Hint names a likely cause that the response body does not state.
	Hint string
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("confluence API error %d: %s", e.StatusCode, e.Body)
	if e.Hint != "" {
		msg += " (" + e.Hint + ")"
	}
	return msg
}
