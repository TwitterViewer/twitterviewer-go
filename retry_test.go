package twitterviewer

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

const repliesJSON = `{"sourceUrl":"s","replies":[],"postsReturned":0,"credits":{"charged":0,"remaining":1}}`

// sequence answers each request with the next handler; the last one repeats.
func sequence(handlers ...http.HandlerFunc) http.HandlerFunc {
	i := 0
	return func(w http.ResponseWriter, r *http.Request) {
		h := handlers[min(i, len(handlers)-1)]
		i++
		h(w, r)
	}
}

func failure(status int, body string, headers ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i+1 < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		w.WriteHeader(status)
		io.WriteString(w, body)
	}
}

// drop breaks off the connection instead of sending a response.
func drop(w http.ResponseWriter, _ *http.Request) {
	conn, _, err := w.(http.Hijacker).Hijack()
	if err == nil {
		// Writing orders this handler before the client for the race detector.
		io.WriteString(conn, "HTTP/")
		conn.Close()
	}
}

func readReplies(c *Client) error {
	_, err := c.Replies(context.Background(), RepliesParams{URL: postURL})
	return err
}

func credits(c *Client) error {
	_, err := c.Credits(context.Background())
	return err
}

// freshConnections stops the transport from replaying requests on reused
// connections, so that request counts show only the retries of this package.
func freshConnections() Option {
	return WithHTTPClient(&http.Client{Transport: &http.Transport{DisableKeepAlives: true}})
}

func TestRetryAfter(t *testing.T) {
	limited := `{"error":{"code":"RATE_LIMITED","message":"m","retryAfterSec":7}}`
	for name, tt := range map[string]struct {
		first http.HandlerFunc
		want  time.Duration
	}{
		"body":         {failure(429, limited), 7 * time.Second},
		"header":       {failure(429, `{"error":{"code":"RATE_LIMITED","message":"m"}}`, "Retry-After", "3"), 3 * time.Second},
		"in progress":  {failure(503, `{"error":{"code":"SERVICE_UNAVAILABLE","message":"m","retryAfterSec":5,"details":{"reason":"IN_PROGRESS"}}}`), 5 * time.Second},
		"server error": {failure(502, `{"error":{"code":"UPSTREAM","message":"m","retryAfterSec":30}}`), 30 * time.Second},
	} {
		client, requests, waits := serve(t, sequence(tt.first, jsonReply(repliesJSON)))
		if err := readReplies(client); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(*requests) != 2 || len(*waits) != 1 || (*waits)[0] != tt.want {
			t.Errorf("%s: requests = %d, waits = %v", name, len(*requests), *waits)
		}
	}
}

func TestLongRetryAfterIsReturned(t *testing.T) {
	client, requests, waits := serve(t, failure(429, `{"error":{"code":"RATE_LIMITED","message":"m","retryAfterSec":3600}}`))
	var apiErr *APIError
	if err := credits(client); !errors.As(err, &apiErr) || apiErr.RetryAfterSec != 3600 {
		t.Fatalf("err = %v", err)
	}
	if len(*requests) != 1 || len(*waits) != 0 {
		t.Errorf("requests = %d, waits = %v", len(*requests), *waits)
	}
}

func TestServerErrorsBackOff(t *testing.T) {
	for _, status := range []int{500, 502, 503} {
		client, requests, waits := serve(t, failure(status, `{"error":{"code":"INTERNAL","message":"m"}}`), WithMaxRetries(3))
		var apiErr *APIError
		if err := readReplies(client); !errors.As(err, &apiErr) || apiErr.Status != status {
			t.Fatalf("err = %v", err)
		}
		if len(*requests) != 4 || len(*waits) != 3 {
			t.Fatalf("requests = %d, waits = %v", len(*requests), *waits)
		}
		for i, ceiling := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second} {
			if d := (*waits)[i]; d < ceiling*3/4 || d > ceiling {
				t.Errorf("wait %d = %v", i, d)
			}
		}
	}
}

func TestBackoffIsCapped(t *testing.T) {
	for _, attempt := range []int{4, 5, 40, 100} {
		if d := backoff(attempt); d < backoffMax*3/4 || d > backoffMax {
			t.Errorf("backoff(%d) = %v", attempt, d)
		}
	}
}

func TestNotRetried(t *testing.T) {
	for status, code := range map[int]ErrorCode{
		400: CodeInvalidInput, 401: CodeUnauthorized, 402: CodeLimitReached, 403: CodeProtected,
		404: CodeNotFound, 410: CodeSuspended, 501: CodeUnsupported,
	} {
		client, requests, _ := serve(t, failure(status, `{"error":{"code":"`+string(code)+`","message":"m"}}`))
		err := credits(client)
		if !IsCode(err, code) {
			t.Errorf("%d: err = %v", status, err)
		}
		if len(*requests) != 1 {
			t.Errorf("%d: requests = %d", status, len(*requests))
		}
	}
}

func TestErrorFields(t *testing.T) {
	client, _, _ := serve(t, failure(402, `{"error":{"code":"LIMIT_REACHED","message":"Not enough credits","details":{"reason":"INSUFFICIENT_CREDITS","required":3,"balance":0}}}`))
	var apiErr *APIError
	if err := credits(client); !errors.As(err, &apiErr) {
		t.Fatalf("err = %v", err)
	}
	if apiErr.Status != 402 || apiErr.Code != CodeLimitReached || apiErr.Message != "Not enough credits" || apiErr.RetryAfterSec != 0 {
		t.Errorf("error = %+v", apiErr)
	}
	if apiErr.Reason() != "INSUFFICIENT_CREDITS" || apiErr.Details["required"] != float64(3) {
		t.Errorf("details = %v", apiErr.Details)
	}
	if got := apiErr.Error(); got != "twitterviewer: 402 LIMIT_REACHED: Not enough credits" {
		t.Errorf("Error() = %q", got)
	}
}

func TestGatewayErrorPage(t *testing.T) {
	client, requests, _ := serve(t, failure(504, "<html>timeout</html>"))
	var apiErr *APIError
	if err := credits(client); !errors.As(err, &apiErr) || apiErr.Code != "" || apiErr.Message != "Gateway Timeout" {
		t.Fatalf("err = %v", err)
	}
	if len(*requests) != 3 {
		t.Errorf("credits requests = %d", len(*requests))
	}
	if err := readReplies(client); err == nil || len(*requests) != 6 {
		t.Errorf("replies: err = %v, requests = %d", err, len(*requests))
	}
}

func TestDroppedConnection(t *testing.T) {
	for name, tt := range map[string]struct {
		call func(*Client) error
		body string
	}{"credits": {credits, balanceJSON}, "replies": {readReplies, repliesJSON}} {
		client, requests, _ := serve(t, sequence(drop, jsonReply(tt.body)), freshConnections())
		if err := tt.call(client); err != nil || len(*requests) != 2 {
			t.Errorf("%s: err = %v, requests = %d", name, err, len(*requests))
		}
	}
}

func TestTimeout(t *testing.T) {
	slow := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	for name, call := range map[string]func(*Client) error{"credits": credits, "replies": readReplies} {
		client, _, waits := serve(t, slow, WithTimeout(50*time.Millisecond), freshConnections())
		if err := call(client); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s: err = %v", name, err)
		}
		if len(*waits) != 2 {
			t.Errorf("%s: waits = %v", name, *waits)
		}
	}
}

type refuseOnce struct {
	calls int
	next  http.RoundTripper
}

func (t *refuseOnce) RoundTrip(r *http.Request) (*http.Response, error) {
	t.calls++
	if t.calls == 1 {
		return nil, &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	}
	return t.next.RoundTrip(r)
}

func TestConnectionFailureIsRetried(t *testing.T) {
	transport := &refuseOnce{next: http.DefaultTransport}
	client, requests, _ := serve(t, jsonReply(repliesJSON), WithHTTPClient(&http.Client{Transport: transport}))
	if err := readReplies(client); err != nil || transport.calls != 2 || len(*requests) != 1 {
		t.Errorf("err = %v, calls = %d", err, transport.calls)
	}
}

func TestZeroRetries(t *testing.T) {
	client, requests, _ := serve(t, failure(500, `{}`), WithMaxRetries(0))
	if err := credits(client); err == nil || len(*requests) != 1 {
		t.Errorf("err = %v, requests = %d", err, len(*requests))
	}
}

func TestCancelledContext(t *testing.T) {
	client, requests, waits := serve(t, jsonReply(balanceJSON))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Credits(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
	if len(*requests) != 0 || len(*waits) != 0 {
		t.Errorf("requests = %d, waits = %v", len(*requests), *waits)
	}
}

func TestContextEndsTheWait(t *testing.T) {
	client, requests, _ := serve(t, failure(429, `{"error":{"code":"RATE_LIMITED","message":"m","retryAfterSec":60}}`))
	client.sleep = sleepContext
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := client.Credits(ctx)
	if !errors.Is(err, context.DeadlineExceeded) || !IsCode(err, CodeRateLimited) {
		t.Errorf("err = %v", err)
	}
	if len(*requests) != 1 {
		t.Errorf("requests = %d", len(*requests))
	}
}
