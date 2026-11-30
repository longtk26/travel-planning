package out

import (
	"context"
	"errors"
	"net"
	"net/url"
)

// GoogleError is a failed Google call. Code is safe to store and show: never a message, URL (Geocoding's contains the
// API key) or query.
type GoogleError struct {
	Code    string // "HTTP_403", "REQUEST_DENIED"…
	Limited bool   // Google's own quota or rate limit
	Err     error  // for the logs; must not contain the request URL
}

func (e *GoogleError) Error() string {
	if e.Err != nil {
		return "google: " + e.Code + ": " + e.Err.Error()
	}
	return "google: " + e.Code
}

func (e *GoogleError) Unwrap() error { return e.Err }

// NetworkError wraps a transport failure without its URL: *url.Error prints the whole request, API key included.
func NetworkError(err error) *GoogleError {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	code := "NETWORK"
	var ne net.Error
	switch {
	case errors.Is(err, context.Canceled):
		code = "CANCELLED"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &ne) && ne.Timeout():
		code = "TIMEOUT"
	}
	return &GoogleError{Code: code, Err: err}
}

type retryKey struct{}

// WithRetryGate makes adapters ask before retrying: Google counts every attempt, so each one is reserved.
func WithRetryGate(ctx context.Context, gate func() error) context.Context {
	return context.WithValue(ctx, retryKey{}, gate)
}

// AllowRetry is called by the adapters before each retry; an error means the limit is reached and stops the call.
func AllowRetry(ctx context.Context) error {
	if gate, ok := ctx.Value(retryKey{}).(func() error); ok {
		return gate()
	}
	return nil
}
