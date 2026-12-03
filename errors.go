package twitterviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ErrorCode identifies the kind of an [APIError]. Codes added to the service later
// are passed through unchanged.
type ErrorCode string

// Error codes of the API.
const (
	CodeInvalidInput          ErrorCode = "INVALID_INPUT"
	CodeUnauthorized          ErrorCode = "UNAUTHORIZED"
	CodeForbidden             ErrorCode = "FORBIDDEN"
	CodeNotFound              ErrorCode = "NOT_FOUND"
	CodeProtected             ErrorCode = "PROTECTED"
	CodeSuspended             ErrorCode = "SUSPENDED"
	CodeConflict              ErrorCode = "CONFLICT"
	CodeLimitReached          ErrorCode = "LIMIT_REACHED"
	CodeRateLimited           ErrorCode = "RATE_LIMITED"
	CodeUpstream              ErrorCode = "UPSTREAM"
	CodeUnsupported           ErrorCode = "UNSUPPORTED"
	CodeInternal              ErrorCode = "INTERNAL"
	CodeTurnstileFailed       ErrorCode = "TURNSTILE_FAILED"
	CodeHumanCheckRequired    ErrorCode = "HUMAN_CHECK_REQUIRED"
	CodeInvalidOrExpiredToken ErrorCode = "INVALID_OR_EXPIRED_TOKEN"
	CodeEmailSendFailed       ErrorCode = "EMAIL_SEND_FAILED"
	CodeEmailNotConfigured    ErrorCode = "EMAIL_NOT_CONFIGURED"
	CodeEmailBlocked          ErrorCode = "EMAIL_BLOCKED"
	CodeServiceUnavailable    ErrorCode = "SERVICE_UNAVAILABLE"
)

// APIError is returned when the server answers with an error status. Retrieve it
// with errors.As.
type APIError struct {
	// Status is the HTTP status code.
	Status int
	// Code is empty when the response did not come from the API itself, for example
	// a gateway error page.
	Code ErrorCode
	// Message is meant for humans; branch on Code.
	Message string
	// RetryAfterSec is the number of seconds to wait before trying again, or 0.
	RetryAfterSec int
	// Details holds extra fields such as "reason", "required" and "balance".
	Details map[string]any
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("twitterviewer: %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("twitterviewer: %d %s: %s", e.Status, e.Code, e.Message)
}

// Reason returns Details["reason"], for example "PLUS_REQUIRED" or
// "INSUFFICIENT_CREDITS", or "".
func (e *APIError) Reason() string {
	reason, _ := e.Details["reason"].(string)
	return reason
}

// IsCode reports whether err is an [APIError] with the given code.
func IsCode(err error, code ErrorCode) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Code == code
}

func newAPIError(status int, header http.Header, body []byte) *APIError {
	var payload struct {
		Error struct {
			Code          ErrorCode      `json:"code"`
			Message       string         `json:"message"`
			RetryAfterSec int            `json:"retryAfterSec"`
			Details       map[string]any `json:"details"`
		} `json:"error"`
	}
	e := &APIError{Status: status}
	if json.Unmarshal(body, &payload) == nil && payload.Error.Code != "" {
		e.Code = payload.Error.Code
		e.Message = payload.Error.Message
		e.RetryAfterSec = payload.Error.RetryAfterSec
		e.Details = payload.Error.Details
	}
	if e.Message == "" {
		e.Message = http.StatusText(status)
	}
	if e.RetryAfterSec == 0 {
		if n := headerInt(header, "Retry-After"); n != nil {
			e.RetryAfterSec = *n
		}
	}
	return e
}
