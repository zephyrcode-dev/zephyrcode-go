package zephyrcode

import (
	"errors"
	"fmt"
)

// Errors returned by the SDK.
var (
	// ErrAuthentication is returned when the API key is invalid, missing, or expired.
	ErrAuthentication = errors.New("invalid or expired API key")

	// ErrRateLimit is returned when the API rate limit is exceeded.
	ErrRateLimit = errors.New("rate limit exceeded")

	// ErrAPI is a generic API error.
	ErrAPI = errors.New("API error")

	// ErrStream is returned when the SSE stream is interrupted or malformed.
	ErrStream = errors.New("stream error")
)

// APIError contains details about an API error response.
type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// IsAuthenticationError returns true if the error is an authentication error.
func IsAuthenticationError(err error) bool {
	if err == nil {
		return false
	}
	if err == ErrAuthentication {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 401
	}
	return false
}

// IsRateLimitError returns true if the error is a rate limit error.
func IsRateLimitError(err error) bool {
	if err == nil {
		return false
	}
	if err == ErrRateLimit {
		return true
	}
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode == 429
	}
	return false
}
