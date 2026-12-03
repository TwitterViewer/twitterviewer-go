package twitterviewer

import (
	"bytes"
	"context"
	"os"
	"testing"
	"time"
)

// TestIntegration calls a running server. It needs TWITTERVIEWER_BASE_URL and
// TWITTERVIEWER_API_KEY, and spends credits.
func TestIntegration(t *testing.T) {
	if os.Getenv("TWITTERVIEWER_BASE_URL") == "" || os.Getenv("TWITTERVIEWER_API_KEY") == "" {
		t.Skip("set TWITTERVIEWER_BASE_URL and TWITTERVIEWER_API_KEY")
	}
	client, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	if _, err := client.Credits(ctx); err != nil {
		t.Fatal(err)
	}
	doc, err := client.SwapProfile(ctx, "NASA", SwapParams{Format: FormatJSON, Max: 3})
	if err != nil {
		t.Fatal(err)
	}
	profile, err := doc.Result()
	if err != nil || len(profile.Posts) == 0 {
		t.Fatalf("profile = %+v, %v", profile, err)
	}
	post := profile.Posts[0]
	params := ConvertParams{URL: post.URL, Scope: ScopePost}

	if result, err := client.Convert(ctx, params); err != nil || result.Posts[0].ID != post.ID {
		t.Fatalf("convert = %+v, %v", result, err)
	}
	if result, err := client.ConvertByQuery(ctx, params); err != nil || result.Credits.Charged != 0 {
		t.Errorf("repeat convert = %+v, %v", result, err)
	}
	if doc, err := client.ConvertDocument(ctx, params); err != nil || len(doc.Body) == 0 {
		t.Errorf("document: %v", err)
	}
	if _, err := client.Replies(ctx, RepliesParams{URL: post.URL, Max: 2}); err != nil {
		t.Errorf("replies: %v", err)
	}
	if _, err := client.SwapPost(ctx, post.Author.Handle, post.ID, SwapParams{Scope: ScopePost}); err != nil {
		t.Errorf("swap post: %v", err)
	}

	params.Format = FormatPDF
	pdf, err := client.ConvertDocument(ctx, params)
	switch {
	case IsCode(err, CodeLimitReached), IsCode(err, CodeServiceUnavailable):
		t.Logf("PDF not available for this account or server: %v", err)
	case err != nil:
		t.Errorf("pdf: %v", err)
	case !bytes.HasPrefix(pdf.Body, []byte("%PDF")):
		t.Error("pdf: not a PDF file")
	}

	bad, err := NewClient(WithAPIKey("tv_live_invalid"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bad.Credits(ctx); !IsCode(err, CodeUnauthorized) {
		t.Errorf("invalid key: %v", err)
	}
}
