package twitterviewer

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Version is the version of this module, sent in the User-Agent header.
const Version = "0.1.2"

// Defaults used by [NewClient].
const (
	DefaultBaseURL    = "https://twitterviewer.ai"
	DefaultTimeout    = 90 * time.Second
	DefaultMaxRetries = 2
)

// ErrMissingAPIKey is returned by [NewClient] when no API key is configured.
var ErrMissingAPIKey = errors.New("twitterviewer: no API key: use WithAPIKey or set TWITTERVIEWER_API_KEY (create one at https://twitterviewer.ai/account/api)")

// Client calls the TwitterViewer API. It is safe for concurrent use.
type Client struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	maxRetries int
	httpClient *http.Client
	sleep      func(context.Context, time.Duration) error
}

// Option configures a [Client].
type Option func(*Client)

// WithAPIKey sets the API key. The default is the TWITTERVIEWER_API_KEY
// environment variable.
func WithAPIKey(key string) Option {
	return func(c *Client) {
		if key != "" {
			c.apiKey = key
		}
	}
}

// WithBaseURL sets the server address. The default is the
// TWITTERVIEWER_BASE_URL environment variable, then [DefaultBaseURL].
func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		if baseURL != "" {
			c.baseURL = baseURL
		}
	}
}

// WithTimeout limits each attempt, including reading the body. Zero disables the
// limit; the context passed to a method still applies to the whole call.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.timeout = timeout }
}

// WithMaxRetries sets how many times a request is retried after the first attempt.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = max(n, 0) }
}

// WithHTTPClient sets the HTTP client used to send requests.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// NewClient returns a client configured from the environment and the options.
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{
		apiKey:     os.Getenv("TWITTERVIEWER_API_KEY"),
		baseURL:    os.Getenv("TWITTERVIEWER_BASE_URL"),
		timeout:    DefaultTimeout,
		maxRetries: DefaultMaxRetries,
		httpClient: &http.Client{},
		sleep:      sleepContext,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	if c.baseURL == "" {
		c.baseURL = DefaultBaseURL
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	u, err := url.Parse(c.baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("twitterviewer: base URL must be an absolute http or https URL")
	}
	return c, nil
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
