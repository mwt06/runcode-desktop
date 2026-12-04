package browserautotool

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// Session is one isolated browser automation instance (one sidecar process).
type Session interface {
	Navigate(ctx context.Context, rawURL string) (NavigateResult, error)
	Snapshot(ctx context.Context, maxNodes int) (SnapshotResult, error)
	Click(ctx context.Context, snapshotID, ref string) error
	Type(ctx context.Context, snapshotID, ref, text string, clear bool) (TypeResult, error)
	Close(ctx context.Context) error
}

type NavigateResult struct {
	URL   string
	Title string
}

type SnapshotNode struct {
	Ref     string
	Role    string
	Name    string
	Value   string
	Enabled bool
	Kind    string
}

type SnapshotResult struct {
	SnapshotID string
	URL        string
	Title      string
	Truncated  bool
	BodyText   string
	Nodes      []SnapshotNode
}

// TypeResult never carries typed plaintext back to the model.
type TypeResult struct {
	TypedChars int
}

const (
	CodeOriginDenied       = "ORIGIN_DENIED"
	CodeStaleRef           = "STALE_REF"
	CodeNotFound           = "NOT_FOUND"
	CodeNotUnique          = "NOT_UNIQUE"
	CodeUnsupportedControl = "UNSUPPORTED_CONTROL"
	CodeTimeout            = "TIMEOUT"
	CodeCancelled          = "CANCELLED"
	CodeDependency         = "DEPENDENCY"
	CodeInternal           = "INTERNAL"
)

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Code == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func coded(code, msg string) error {
	return &Error{Code: code, Message: msg}
}

// AllowURL accepts navigable http(s) URLs without embedded credentials.
func AllowURL(rawURL string) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return coded(CodeOriginDenied, "无效 URL："+rawURL)
	}
	if !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" {
		return coded(CodeOriginDenied, "只允许 http/https，拒绝 "+u.Scheme)
	}
	if u.User != nil {
		return coded(CodeOriginDenied, "URL 不得包含嵌入式凭据")
	}
	return nil
}
