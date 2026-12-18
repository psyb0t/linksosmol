// Package api defines the wire types for the link management endpoints.
package api //nolint:revive // API is the layer's name.

import "time"

type RedirectMode string

const (
	RedirectHTTP RedirectMode = "http"
	RedirectHTML RedirectMode = "html"

	DefaultLimit = 50
	MaxLimit     = 100
	MaxOffset    = 1_000_000
)

type Redirect struct {
	Mode         RedirectMode `json:"mode"`
	StatusCode   int          `json:"statusCode,omitempty"`
	DelaySeconds int          `json:"delaySeconds"`
	Message      string       `json:"message,omitempty"`
}

type Link struct {
	Code      string    `json:"code"`
	Path      string    `json:"path"`
	TargetURL string    `json:"targetUrl"`
	Redirect  Redirect  `json:"redirect"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CreateLink struct {
	Code      string    `json:"code"`
	TargetURL string    `json:"targetUrl"`
	Redirect  *Redirect `json:"redirect"`
}

type PatchLink struct {
	TargetURL *string   `json:"targetUrl"`
	Redirect  *Redirect `json:"redirect"`
}

type LinkPage struct {
	Items   []Link `json:"items"`
	Limit   int    `json:"limit"`
	Offset  int    `json:"offset"`
	HasMore bool   `json:"hasMore"`
}
