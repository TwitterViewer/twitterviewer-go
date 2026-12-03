package twitterviewer

import (
	"context"
	"errors"
	"net/http"
)

const convertPath = "/api/v1/convert"

var errPDFResult = errors.New("twitterviewer: use ConvertDocument for FormatPDF")

// Convert converts a post, thread or profile and returns structured data
// (POST /api/v1/convert). Leave params.Format empty, or set [FormatObsidian] to
// receive Obsidian Markdown in the Markdown field.
func (c *Client) Convert(ctx context.Context, params ConvertParams) (*ConvertResult, error) {
	if params.Format == FormatPDF {
		return nil, errPDFResult
	}
	if params.Format == "" {
		params.Format = FormatJSON
	}
	return c.convertResult(ctx, request{method: http.MethodPost, path: convertPath, body: params})
}

// ConvertByQuery is [Client.Convert] sent as GET /api/v1/convert.
func (c *Client) ConvertByQuery(ctx context.Context, params ConvertParams) (*ConvertResult, error) {
	if params.Format == FormatPDF {
		return nil, errPDFResult
	}
	if params.Format == "" {
		params.Format = FormatJSON
	}
	return c.convertResult(ctx, request{method: http.MethodGet, path: convertPath, query: params.query()})
}

// ConvertDocument converts a link and returns only the rendered document
// (POST /api/v1/convert). params.Format is [FormatMarkdown] when empty;
// [FormatPDF] returns a PDF file.
func (c *Client) ConvertDocument(ctx context.Context, params ConvertParams) (*Document, error) {
	if params.Format == "" {
		params.Format = FormatMarkdown
	}
	return c.sendDocument(ctx, request{method: http.MethodPost, path: convertPath, body: params}, params.Format)
}

func (c *Client) convertResult(ctx context.Context, r request) (*ConvertResult, error) {
	var result ConvertResult
	rate, err := c.sendJSON(ctx, r, &result)
	if err != nil {
		return nil, err
	}
	result.RateLimitRemaining = rate
	return &result, nil
}
