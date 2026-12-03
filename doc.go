// Package twitterviewer is a client for the TwitterViewer API
// (https://twitterviewer.ai): read public X (Twitter) posts, threads, profiles,
// and replies as structured data, Markdown, plain text or PDF.
//
//	client, err := twitterviewer.NewClient() // reads TWITTERVIEWER_API_KEY
//	if err != nil {
//		return err
//	}
//	result, err := client.Convert(ctx, twitterviewer.ConvertParams{URL: "@NASA", Max: 10})
//
// TwitterViewer is an independent service, not the official X API. The API needs
// a Plus subscription: other accounts get a 402 [*APIError] whose Reason is
// "PLUS_REQUIRED".
//
// # Credits
//
// 1 credit is 1 post returned; a quoted post counts as one more post. A repeated
// request by the same account within 10 minutes returns the first result and is
// not charged again: the same conversion (link, scope, max, replies, reposts) or
// the same replies (post id and max). A partial result is charged anew once the
// account has more credits.
//
// # Errors and retries
//
// Error statuses are returned as [*APIError]. Every method retries connection
// failures, timeouts, dropped connections, rate limits (429) and server errors
// (5xx except 501), waiting the time the server asks for or backing off
// exponentially. Retrying does not charge twice.
package twitterviewer
