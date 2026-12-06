# TwitterViewer Go SDK

Official Go client for the [TwitterViewer](https://twitterviewer.ai) API: read public X (Twitter) posts, threads, profiles and replies as structured data, Markdown, plain text or PDF.

**Just want to read X in a browser?** [TwitterViewer.app](https://twitterviewer.app) is the TwitterViewer web app: paste a post link or @username to read public X posts, threads, replies and profiles, no X account needed. [twitterviewer.ai](https://twitterviewer.ai) is the developer API that this SDK calls.

TwitterViewer is an independent service, not the official X API. All X access is read-only.

## Install

```bash
go get github.com/TwitterViewer/twitterviewer-go
```

Go 1.22 or newer. Standard library only.

## Quickstart

The API needs a [Plus](https://twitterviewer.ai/pricing) subscription. Create an API key on the [account page](https://twitterviewer.ai/account/api) and export it:

```bash
export TWITTERVIEWER_API_KEY=tv_live_...
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/TwitterViewer/twitterviewer-go"
)

func main() {
	client, err := twitterviewer.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	result, err := client.Convert(context.Background(), twitterviewer.ConvertParams{
		URL: "https://x.com/NASA/status/1234567890",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Title)
	fmt.Println(result.Markdown)
	fmt.Printf("%d credits used, %d left\n", result.Credits.Charged, result.Credits.Remaining)
}
```

## Configuration

```go
client, err := twitterviewer.NewClient(
	twitterviewer.WithAPIKey("tv_live_..."),                // default: TWITTERVIEWER_API_KEY
	twitterviewer.WithBaseURL("https://twitterviewer.ai"),  // default: TWITTERVIEWER_BASE_URL, then this
	twitterviewer.WithTimeout(90*time.Second),              // per attempt, 0 to disable
	twitterviewer.WithMaxRetries(2),                        // retries after the first attempt
	twitterviewer.WithHTTPClient(&http.Client{}),           // proxies, transports
)
```

A `Client` is safe for concurrent use. Every method takes a `context.Context` that bounds the whole call, including retry waits.

## Methods

| Method | API operation |
| --- | --- |
| `Convert` | `POST /api/v1/convert` |
| `ConvertByQuery` | `GET /api/v1/convert` |
| `ConvertDocument` | `POST /api/v1/convert`, document or PDF body |
| `Replies` | `GET /api/v1/replies` |
| `Credits` | `GET /api/v1/credits` |
| `SwapProfile` | `GET /api/v1/swap/{handle}` |
| `SwapPost` | `GET /api/v1/swap/{handle}/status/{id}` |

Zero values in a params struct are not sent, so the server default applies. Counts that X does not report are `nil` pointers.

### Convert

A post link returns the author's thread by default. A profile link or `@handle` returns recent posts.

```go
conversation, err := client.Convert(ctx, twitterviewer.ConvertParams{
	URL:   "https://x.com/NASA/status/1234567890",
	Scope: twitterviewer.ScopeConversation,
})

profile, err := client.Convert(ctx, twitterviewer.ConvertParams{
	URL:     "@NASA",
	Max:     50,
	Replies: true,
})
for _, tweet := range profile.Posts {
	if tweet.LikeCount != nil {
		fmt.Println(*tweet.LikeCount, tweet.Text)
	}
}
if profile.Author.IsFullProfile() {
	fmt.Println(profile.Author.Bio)
}
```

| Field | Values | Applies to |
| --- | --- | --- |
| `Scope` | `ScopeThread` (default), `ScopePost`, `ScopeConversation` | post links |
| `Format` | empty or `FormatObsidian` for `Convert` | `Markdown` field |
| `Stats` | `StatsAll` (default), `StatsRoot`, `StatsOff` | rendered documents |
| `Max` | 1 to 200, default 20 | profile links |
| `Replies`, `Reposts` | `bool`, default `false` | profile links |
| `Paper` | `PaperA4` (default), `PaperLetter` | PDF |

### ConvertByQuery

The same call sent as a `GET` request.

```go
result, err := client.ConvertByQuery(ctx, twitterviewer.ConvertParams{URL: "@NASA", Max: 5})
```

### ConvertDocument

Returns only the document: Markdown (default), Obsidian, plain text or PDF.

```go
doc, err := client.ConvertDocument(ctx, twitterviewer.ConvertParams{URL: "@NASA", Format: twitterviewer.FormatText})
fmt.Println(doc.String())

pdf, err := client.ConvertDocument(ctx, twitterviewer.ConvertParams{
	URL:    "https://x.com/NASA/status/1234567890",
	Format: twitterviewer.FormatPDF,
	Paper:  twitterviewer.PaperLetter,
})
if err != nil {
	return err
}
err = os.WriteFile("thread.pdf", pdf.Body, 0o644)
```

`pdf.Filename` holds the name suggested by the server.

### Replies

```go
result, err := client.Replies(ctx, twitterviewer.RepliesParams{URL: "https://x.com/NASA/status/1234567890", Max: 40})
```

### Credits

```go
balance, err := client.Credits(ctx)
fmt.Println(balance.Total, balance.Plan.Remaining, balance.Purchased.Remaining, balance.Unlimited)
```

### SwapProfile and SwapPost

The path form of a conversion: the same path as on x.com. Both return a `Document`, Markdown by default.

```go
markdown, err := client.SwapProfile(ctx, "NASA", twitterviewer.SwapParams{Max: 10})

doc, err := client.SwapPost(ctx, "NASA", "1234567890", twitterviewer.SwapParams{Format: twitterviewer.FormatJSON})
if err != nil {
	return err
}
result, err := doc.Result() // *ConvertResult
```

## Errors

Error statuses are returned as `*APIError` with `Status`, `Code`, `Message`, `RetryAfterSec` and `Details`.

```go
var apiErr *twitterviewer.APIError
switch {
case errors.As(err, &apiErr) && apiErr.Code == twitterviewer.CodeLimitReached:
	fmt.Println(apiErr.Reason()) // PLUS_REQUIRED or INSUFFICIENT_CREDITS
case twitterviewer.IsCode(err, twitterviewer.CodeRateLimited):
	// still limited after the retries
case errors.Is(err, context.DeadlineExceeded):
	// the timeout or your context expired
case err != nil:
	log.Print(err)
}
```

| Constant | Status | Meaning |
| --- | --- | --- |
| `CodeInvalidInput` | 400 | Missing or invalid parameter, or not an X link. |
| `CodeUnauthorized` | 401 | Missing or unknown API key. |
| `CodeLimitReached` | 402 | No Plus plan (`PLUS_REQUIRED`), or not enough credits (`INSUFFICIENT_CREDITS`). |
| `CodeProtected` | 403 | The X account is protected. |
| `CodeNotFound` | 404 | The post or account does not exist. |
| `CodeSuspended` | 410 | The X account is suspended. |
| `CodeRateLimited` | 429 | Too many requests. |
| `CodeInternal` | 500 | Unexpected server error. |
| `CodeUnsupported` | 501 | No data source can serve the request right now. |
| `CodeUpstream` | 502 | The X data source or PDF rendering failed. |
| `CodeServiceUnavailable` | 503 | Part of the service is unavailable. |

The package also defines constants for the remaining codes of the API specification.

## Retries

Every method follows the same rules. Up to two retries by default (`WithMaxRetries`):

- Connection failures, timeouts and dropped connections: exponential backoff with jitter.
- `429` and `5xx`, including gateway error pages without a JSON body and `503` with `details.reason = IN_PROGRESS`: waits `RetryAfterSec` when sent, otherwise exponential backoff.
- `402`, other `4xx` and `501 UNSUPPORTED` are not retried.
- If the server asks to wait more than 120 seconds, the error is returned immediately.
- Cancelling your context stops both the request and the wait.

Retrying does not charge twice: see [Credits and rate limits](#credits-and-rate-limits).

## Credits and rate limits

- **1 credit = 1 post returned.** A quoted post counts as one more post. Author profile data is free.
- **A repeated request by the same account within 10 minutes returns the first result and is not charged again**, so retries are safe. The same request means:
  - convert: the same link (case-insensitive) with the same `scope`, `max`, `replies` and `reposts`. Changing `format` or `stats` does not matter; PDF is tracked separately.
  - replies: the same post id and `max`.
- If the first result was partial (limited by the balance) and the account now has credits, the request is treated as new and charged.
- An identical request sent while the first is still running waits for its result. If it is still running after a minute, the server answers `503` (`IN_PROGRESS`) with a retry delay.
- Errors and empty results are free.
- Plus adds 3,000 credits a month.
- 30 requests a minute per account. Every authenticated request counts, including `Credits` and failed calls.

## Development

```bash
go vet ./...
go test ./...
```

Integration tests run only when both variables are set. They spend credits.

```bash
TWITTERVIEWER_BASE_URL=http://localhost:3400 TWITTERVIEWER_API_KEY=tv_live_... go test -run Integration -v ./...
```

## License

MIT
