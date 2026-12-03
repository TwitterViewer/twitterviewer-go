package twitterviewer

import (
	"context"
	"net/http"
	"net/url"
)

// Replies reads the replies under a post (GET /api/v1/replies).
func (c *Client) Replies(ctx context.Context, params RepliesParams) (*RepliesResult, error) {
	query := url.Values{"url": {params.URL}}
	setInt(query, "max", params.Max)
	var result RepliesResult
	rate, err := c.sendJSON(ctx, request{method: http.MethodGet, path: "/api/v1/replies", query: query}, &result)
	if err != nil {
		return nil, err
	}
	result.RateLimitRemaining = rate
	return &result, nil
}
