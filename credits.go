package twitterviewer

import (
	"context"
	"net/http"
)

// Credits returns the credit balance (GET /api/v1/credits). It costs no credits
// but counts toward the rate limit.
func (c *Client) Credits(ctx context.Context) (*CreditBalance, error) {
	var balance CreditBalance
	rate, err := c.sendJSON(ctx, request{method: http.MethodGet, path: "/api/v1/credits"}, &balance)
	if err != nil {
		return nil, err
	}
	balance.RateLimitRemaining = rate
	return &balance, nil
}
