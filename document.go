package twitterviewer

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
)

// Document is a rendered conversion: Markdown, Obsidian Markdown, plain text, PDF
// or, from the swap methods with [FormatJSON], JSON.
type Document struct {
	// ContentType is the media type of Body.
	ContentType string
	Body        []byte
	// Filename is the file name the server suggests for a PDF.
	Filename string
	// PostsReturned counts the posts of a text or Markdown document, quoted posts
	// included. It is nil for other formats.
	PostsReturned      *int
	Credits            *Credits
	RateLimitRemaining *int
}

// String returns the body as text.
func (d *Document) String() string { return string(d.Body) }

// Result decodes a JSON document.
func (d *Document) Result() (*ConvertResult, error) {
	if mediaType, _, _ := mime.ParseMediaType(d.ContentType); mediaType != "application/json" {
		return nil, fmt.Errorf("twitterviewer: document is %q, not JSON: request FormatJSON", d.ContentType)
	}
	var result ConvertResult
	if err := json.Unmarshal(d.Body, &result); err != nil {
		return nil, fmt.Errorf("twitterviewer: decode document: %w", err)
	}
	result.RateLimitRemaining = d.RateLimitRemaining
	return &result, nil
}

var mediaTypes = map[Format]string{
	FormatJSON:     "application/json",
	FormatMarkdown: "text/markdown",
	FormatObsidian: "text/markdown",
	FormatText:     "text/plain",
	FormatPDF:      "application/pdf",
}

func (c *Client) sendDocument(ctx context.Context, r request, format Format) (*Document, error) {
	accept, ok := mediaTypes[format]
	if !ok {
		return nil, fmt.Errorf("twitterviewer: unknown format %q", format)
	}
	r.accept = accept
	res, err := c.send(ctx, r)
	if err != nil {
		return nil, err
	}
	doc := &Document{
		ContentType:        res.header.Get("Content-Type"),
		Body:               res.body,
		PostsReturned:      headerInt(res.header, "X-Posts-Returned"),
		RateLimitRemaining: headerInt(res.header, "X-Ratelimit-Remaining"),
	}
	// Obsidian documents are served as text/markdown. Anything else, such as an HTML
	// page from a wrong base URL, is not a document.
	if got, _, _ := mime.ParseMediaType(doc.ContentType); got != accept {
		return nil, fmt.Errorf("twitterviewer: %s %s: unexpected content type %q", r.method, r.path, doc.ContentType)
	}
	if _, params, err := mime.ParseMediaType(res.header.Get("Content-Disposition")); err == nil {
		doc.Filename = params["filename"]
	}
	charged := headerInt(res.header, "X-Credits-Charged")
	remaining := headerInt(res.header, "X-Credits-Remaining")
	if charged != nil && remaining != nil {
		doc.Credits = &Credits{Charged: *charged, Remaining: *remaining}
	}
	return doc, nil
}
