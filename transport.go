package twitterviewer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MaxRetryAfter is the longest wait requested by the server that the client sleeps
// through. A longer one returns the error immediately.
const MaxRetryAfter = 120 * time.Second

const (
	backoffBase = 500 * time.Millisecond
	backoffMax  = 8 * time.Second
)

type request struct {
	method string
	path   string
	query  url.Values
	body   any
	accept string
}

type response struct {
	header http.Header
	body   []byte
}

// send performs a request, retrying as described in the package documentation.
func (c *Client) send(ctx context.Context, r request) (*response, error) {
	var payload []byte
	if r.body != nil {
		var err error
		if payload, err = json.Marshal(r.body); err != nil {
			return nil, fmt.Errorf("twitterviewer: encode request: %w", err)
		}
	}
	target := c.baseURL + r.path
	if len(r.query) > 0 {
		target += "?" + r.query.Encode()
	}

	for attempt := 0; ; attempt++ {
		res, status, err := c.attempt(ctx, r, target, payload)
		var delay time.Duration
		retry := false
		switch {
		case err != nil:
			err = fmt.Errorf("twitterviewer: %s %s: %w", r.method, r.path, err)
			if ctx.Err() == nil {
				delay, retry = backoff(attempt), true
			}
		case status >= 200 && status < 300:
			return res, nil
		default:
			apiErr := newAPIError(status, res.header, res.body)
			err = apiErr
			delay, retry = retryDelay(apiErr, attempt)
		}
		if !retry || attempt >= c.maxRetries {
			return nil, err
		}
		if sleepErr := c.sleep(ctx, delay); sleepErr != nil {
			// Keep both: why we were waiting and why the wait ended.
			return nil, errors.Join(sleepErr, err)
		}
	}
}

// attempt sends the request once and reads the whole response.
func (c *Client) attempt(ctx context.Context, r request, target string, payload []byte) (*response, int, error) {
	if c.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, r.method, target, body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", r.accept)
	req.Header.Set("User-Agent", "twitterviewer-go/"+Version)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	httpRes, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer httpRes.Body.Close()
	data, err := io.ReadAll(httpRes.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("read response: %w", err)
	}
	return &response{header: httpRes.Header, body: data}, httpRes.StatusCode, nil
}

func retryDelay(e *APIError, attempt int) (time.Duration, bool) {
	// 501 means no data source can serve the request; the server caches that answer.
	if e.Status != http.StatusTooManyRequests && (e.Status < 500 || e.Status == http.StatusNotImplemented) {
		return 0, false
	}
	if e.RetryAfterSec <= 0 {
		return backoff(attempt), true
	}
	if e.RetryAfterSec > int(MaxRetryAfter/time.Second) {
		return 0, false
	}
	return time.Duration(e.RetryAfterSec) * time.Second, true
}

// backoff doubles with every attempt, with up to 25% jitter.
func backoff(attempt int) time.Duration {
	d := backoffMax
	if attempt < 5 {
		d = min(backoffBase<<attempt, backoffMax)
	}
	return time.Duration(float64(d) * (0.75 + 0.25*rand.Float64()))
}

// sendJSON performs a request and decodes the JSON body into v. It returns the
// remaining requests of the current minute, or nil when the account has no limit.
func (c *Client) sendJSON(ctx context.Context, r request, v any) (*int, error) {
	r.accept = "application/json"
	res, err := c.send(ctx, r)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(res.body, v); err != nil {
		return nil, fmt.Errorf("twitterviewer: decode response of %s %s: %w", r.method, r.path, err)
	}
	return headerInt(res.header, "X-Ratelimit-Remaining"), nil
}

func headerInt(h http.Header, name string) *int {
	n, err := strconv.Atoi(strings.TrimSpace(h.Get(name)))
	if err != nil {
		return nil
	}
	return &n
}
