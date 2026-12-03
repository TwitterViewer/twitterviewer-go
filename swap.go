package twitterviewer

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

var (
	handlePattern = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
	postIDPattern = regexp.MustCompile(`^[0-9]{1,25}$`)
)

// SwapProfile converts the recent posts of a profile, addressed like its path on
// x.com (GET /api/v1/swap/{handle}). The handle may start with "@".
func (c *Client) SwapProfile(ctx context.Context, handle string, params SwapParams) (*Document, error) {
	path, err := profilePath(handle)
	if err != nil {
		return nil, err
	}
	return c.swap(ctx, path, params)
}

// SwapPost converts a post, and by default its thread, addressed like its path on
// x.com (GET /api/v1/swap/{handle}/status/{id}).
func (c *Client) SwapPost(ctx context.Context, handle, postID string, params SwapParams) (*Document, error) {
	path, err := profilePath(handle)
	if err != nil {
		return nil, err
	}
	if !postIDPattern.MatchString(postID) {
		return nil, fmt.Errorf("twitterviewer: not a post id: %q", postID)
	}
	return c.swap(ctx, path+"/status/"+postID, params)
}

func profilePath(handle string) (string, error) {
	name := strings.TrimPrefix(handle, "@")
	if !handlePattern.MatchString(name) {
		return "", fmt.Errorf("twitterviewer: not an X username: %q", handle)
	}
	return "/api/v1/swap/" + name, nil
}

func (c *Client) swap(ctx context.Context, path string, p SwapParams) (*Document, error) {
	if p.Format == "" {
		p.Format = FormatMarkdown
	}
	query := ConvertParams{
		Scope: p.Scope, Format: p.Format, Stats: p.Stats, Max: p.Max,
		Replies: p.Replies, Reposts: p.Reposts, Paper: p.Paper,
	}.query()
	return c.sendDocument(ctx, request{method: http.MethodGet, path: path, query: query}, p.Format)
}
