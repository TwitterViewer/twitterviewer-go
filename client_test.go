package twitterviewer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

const (
	postURL = "https://x.com/NASA/status/100"

	tweetJSON = `{
		"id":"100","url":"https://x.com/NASA/status/100",
		"author":{"id":"1","handle":"NASA","name":"NASA","avatarUrl":null,"verified":true,"verifiedType":null,"protected":false},
		"text":"Hello","lang":null,"createdAt":"2026-11-30T12:34:56.789Z",
		"replyCount":0,"repostCount":2,"likeCount":null,"quoteCount":null,"bookmarkCount":null,"viewCount":4,
		"media":[{"id":"m","kind":"video","url":"u","width":1,"height":2,"altText":null,"durationMs":1000,
			"variants":[{"url":"v","contentType":"video/mp4","bitrate":832000,"width":null,"height":null}]}],
		"quoted":{"id":"99","url":"u","author":{"id":"1","handle":"NASA","name":"NASA","avatarUrl":null,"verified":true,"verifiedType":"blue","protected":false},
			"text":"q","lang":"en","createdAt":"2026-11-29T00:00:00.000Z","replyCount":null,"repostCount":null,"likeCount":null,"quoteCount":null,"bookmarkCount":null,"viewCount":null,
			"media":[],"quoted":null,"repostedBy":null,"inReplyTo":null,"conversationId":null,"pinned":false},
		"repostedBy":null,"inReplyTo":{"tweetId":"98","handle":"NASA"},"conversationId":"100","pinned":true,
		"poll":{"options":[{"label":"Yes","votes":5}],"totalVotes":5,"endsAt":"2026-12-01T00:00:00.000Z","ended":false},
		"someFutureField":1}`

	convertJSON = `{"kind":"thread","title":"Hello","sourceUrl":"https://x.com/NASA/status/100",
		"author":{"id":"1","handle":"NASA","name":"NASA","avatarUrl":null,"verified":true,"verifiedType":null,"protected":false,
			"bannerUrl":null,"bio":"Space","location":null,"website":null,"followers":10,"following":1,"postsCount":5,"likesCount":null,"mediaCount":null,"createdAt":null,"pinnedTweetIds":[]},
		"markdown":"# Hello","text":"Hello","posts":[` + tweetJSON + `],"replies":[],"postsReturned":2,"wordCount":1,
		"credits":{"charged":2,"remaining":48}}`

	balanceJSON = `{"total":50,"unlimited":false,"plan":{"remaining":0,"granted":0,"expiresAt":null},"purchased":{"remaining":50}}`
)

type captured struct {
	method, path string
	query        map[string]string
	header       http.Header
	body         string
}

// serve returns a client pointed at a test server and the requests it received.
// Retry waits are recorded instead of slept.
func serve(t *testing.T, handler http.HandlerFunc, opts ...Option) (*Client, *[]captured, *[]time.Duration) {
	t.Helper()
	var requests []captured
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		query := map[string]string{}
		for key, values := range r.URL.Query() {
			query[key] = strings.Join(values, ",")
		}
		requests = append(requests, captured{r.Method, r.URL.Path, query, r.Header.Clone(), string(body)})
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(append([]Option{WithAPIKey("tv_live_test"), WithBaseURL(server.URL + "/")}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	var waits []time.Duration
	client.sleep = func(ctx context.Context, d time.Duration) error {
		waits = append(waits, d)
		return ctx.Err()
	}
	return client, &requests, &waits
}

func reply(contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("X-Credits-Charged", "2")
		w.Header().Set("X-Credits-Remaining", "48")
		w.Header().Set("X-Ratelimit-Remaining", "9")
		if contentType == "application/pdf" {
			w.Header().Set("Content-Disposition", `inline; filename="Hello.pdf"`)
		} else {
			w.Header().Set("X-Posts-Returned", "2")
		}
		io.WriteString(w, body)
	}
}

func jsonReply(body string) http.HandlerFunc { return reply("application/json", body) }

func assertJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s, want %s", got, want)
	}
}

func TestConvert(t *testing.T) {
	client, requests, _ := serve(t, jsonReply(convertJSON))
	result, err := client.Convert(context.Background(), ConvertParams{URL: postURL, Scope: ScopeConversation, Max: 5})
	if err != nil {
		t.Fatal(err)
	}
	req := (*requests)[0]
	if req.method != "POST" || req.path != "/api/v1/convert" {
		t.Errorf("request = %s %s", req.method, req.path)
	}
	assertJSON(t, req.body, `{"url":"`+postURL+`","scope":"conversation","format":"json","max":5}`)
	for name, want := range map[string]string{
		"Authorization": "Bearer tv_live_test",
		"Accept":        "application/json",
		"Content-Type":  "application/json",
		"User-Agent":    "twitterviewer-go/" + Version,
	} {
		if got := req.header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if result.PostsReturned != 2 || result.Credits.Remaining != 48 || *result.RateLimitRemaining != 9 {
		t.Errorf("result = %+v", result)
	}
	if !result.Author.IsFullProfile() || *result.Author.Followers != 10 || result.Author.Handle != "NASA" {
		t.Errorf("author = %+v", result.Author)
	}
	post := result.Posts[0]
	if !post.CreatedAt.Equal(time.Date(2026, 11, 30, 12, 34, 56, 789e6, time.UTC)) {
		t.Errorf("createdAt = %v", post.CreatedAt)
	}
	if post.LikeCount != nil || post.ReplyCount == nil || *post.ReplyCount != 0 {
		t.Error("unknown and zero counts must stay distinct")
	}
	if post.Quoted.ID != "99" || post.InReplyTo.TweetID != "98" || *post.Poll.Options[0].Votes != 5 || post.Media[0].Variants[0].ContentType != "video/mp4" {
		t.Errorf("post = %+v", post)
	}
}

func TestShortAuthor(t *testing.T) {
	var result ConvertResult
	short := `{"author":{"id":"1","handle":"NASA","name":"NASA","avatarUrl":null,"verified":false,"verifiedType":null,"protected":false}}`
	if err := json.Unmarshal([]byte(short), &result); err != nil {
		t.Fatal(err)
	}
	if result.Author.IsFullProfile() {
		t.Error("short author reported as full profile")
	}
}

func TestConvertByQuery(t *testing.T) {
	client, requests, _ := serve(t, jsonReply(convertJSON))
	_, err := client.ConvertByQuery(context.Background(), ConvertParams{URL: "@NASA", Max: 5, Replies: true, Format: FormatObsidian})
	if err != nil {
		t.Fatal(err)
	}
	req := (*requests)[0]
	want := map[string]string{"url": "@NASA", "format": "obsidian", "max": "5", "replies": "true"}
	if req.method != "GET" || !reflect.DeepEqual(req.query, want) || req.body != "" {
		t.Errorf("request = %+v", req)
	}
}

func TestConvertRejectsPDF(t *testing.T) {
	client, requests, _ := serve(t, jsonReply(convertJSON))
	for _, call := range []func(context.Context, ConvertParams) (*ConvertResult, error){client.Convert, client.ConvertByQuery} {
		if _, err := call(context.Background(), ConvertParams{URL: postURL, Format: FormatPDF}); err == nil {
			t.Error("expected an error")
		}
	}
	if len(*requests) != 0 {
		t.Error("nothing should be sent")
	}
}

func TestConvertDocument(t *testing.T) {
	tests := []struct {
		format      Format
		contentType string
		accept      string
	}{
		{"", "text/markdown; charset=utf-8", "text/markdown"},
		{FormatObsidian, "text/markdown; charset=utf-8", "text/markdown"},
		{FormatText, "text/plain; charset=utf-8", "text/plain"},
		{FormatPDF, "application/pdf", "application/pdf"},
	}
	for _, tt := range tests {
		client, requests, _ := serve(t, reply(tt.contentType, "body\x00\xff"))
		doc, err := client.ConvertDocument(context.Background(), ConvertParams{URL: postURL, Format: tt.format})
		if err != nil {
			t.Fatal(err)
		}
		if got := (*requests)[0].header.Get("Accept"); got != tt.accept {
			t.Errorf("%q: Accept = %q", tt.format, got)
		}
		if doc.String() != "body\x00\xff" || doc.Credits.Charged != 2 || *doc.RateLimitRemaining != 9 {
			t.Errorf("%q: document = %+v", tt.format, doc)
		}
		if tt.format == FormatPDF {
			if doc.Filename != "Hello.pdf" || doc.PostsReturned != nil {
				t.Errorf("pdf = %+v", doc)
			}
		} else if *doc.PostsReturned != 2 {
			t.Errorf("%q: posts returned = %v", tt.format, doc.PostsReturned)
		}
		if _, err := doc.Result(); err == nil {
			t.Error("Result must fail on a non-JSON document")
		}
	}
}

func TestPDFFilename(t *testing.T) {
	for disposition, want := range map[string]string{
		`inline; filename="thread.pdf"; filename*=UTF-8''%E6%9D%B1%E4%BA%AC.pdf`: "\u6771\u4eac.pdf",
		`inline; filename="Hello.pdf"`:                                           "Hello.pdf",
		`inline`:                                                                 "",
	} {
		client, _, _ := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", disposition)
		})
		doc, err := client.ConvertDocument(context.Background(), ConvertParams{URL: postURL, Format: FormatPDF})
		if err != nil || doc.Filename != want {
			t.Errorf("%s: filename = %q, err = %v", disposition, doc.Filename, err)
		}
	}
}

func TestReplies(t *testing.T) {
	client, requests, _ := serve(t, jsonReply(`{"sourceUrl":"s","replies":[`+tweetJSON+`],"postsReturned":1,"credits":{"charged":2,"remaining":1}}`))
	replies, err := client.Replies(context.Background(), RepliesParams{URL: postURL, Max: 3})
	if err != nil {
		t.Fatal(err)
	}
	if replies.SourceURL != "s" || len(replies.Replies) != 1 || replies.Credits.Charged != 2 || *replies.RateLimitRemaining != 9 {
		t.Errorf("replies = %+v", replies)
	}
	req := (*requests)[0]
	if want := map[string]string{"url": postURL, "max": "3"}; req.path != "/api/v1/replies" || !reflect.DeepEqual(req.query, want) {
		t.Errorf("request = %+v", req)
	}
}

func TestCredits(t *testing.T) {
	client, _, _ := serve(t, jsonReply(balanceJSON))
	balance, err := client.Credits(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if balance.Total != 50 || balance.Purchased.Remaining != 50 || balance.Plan.ExpiresAt != nil || *balance.RateLimitRemaining != 9 {
		t.Errorf("balance = %+v", balance)
	}
}

func TestSwap(t *testing.T) {
	client, requests, _ := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("format") {
		case "json":
			jsonReply(convertJSON)(w, r)
		default:
			reply("text/markdown", "# Hello")(w, r)
		}
	})
	profile, err := client.SwapProfile(context.Background(), "@NASA", SwapParams{Max: 3})
	if err != nil {
		t.Fatal(err)
	}
	post, err := client.SwapPost(context.Background(), "NASA", "100", SwapParams{Format: FormatJSON, Scope: ScopePost})
	if err != nil {
		t.Fatal(err)
	}
	if profile.String() != "# Hello" {
		t.Errorf("profile = %q", profile.String())
	}
	result, err := post.Result()
	if err != nil || result.Title != "Hello" || *result.RateLimitRemaining != 9 {
		t.Errorf("result = %+v, %v", result, err)
	}
	first, second := (*requests)[0], (*requests)[1]
	if first.path != "/api/v1/swap/NASA" || !reflect.DeepEqual(first.query, map[string]string{"format": "markdown", "max": "3"}) {
		t.Errorf("profile request = %+v", first)
	}
	if second.path != "/api/v1/swap/NASA/status/100" || !reflect.DeepEqual(second.query, map[string]string{"format": "json", "scope": "post"}) {
		t.Errorf("post request = %+v", second)
	}
}

func TestInvalidArguments(t *testing.T) {
	client, requests, _ := serve(t, jsonReply(convertJSON))
	ctx := context.Background()
	for _, handle := range []string{"", "../credits", "a/b", strings.Repeat("a", 16)} {
		if _, err := client.SwapProfile(ctx, handle, SwapParams{}); err == nil {
			t.Errorf("handle %q accepted", handle)
		}
	}
	for _, id := range []string{"", "abc", "1/2"} {
		if _, err := client.SwapPost(ctx, "NASA", id, SwapParams{}); err == nil {
			t.Errorf("post id %q accepted", id)
		}
	}
	if _, err := client.ConvertDocument(ctx, ConvertParams{URL: postURL, Format: "docx"}); err == nil {
		t.Error("unknown format accepted")
	}
	if len(*requests) != 0 {
		t.Error("nothing should be sent")
	}
}

func TestUnusableResponses(t *testing.T) {
	client, _, _ := serve(t, reply("text/html", "<html></html>"))
	if _, err := client.Credits(context.Background()); err == nil {
		t.Error("HTML decoded as a balance")
	}
	if _, err := client.ConvertDocument(context.Background(), ConvertParams{URL: postURL}); err == nil {
		t.Error("HTML returned as a document")
	}
}

func TestConfiguration(t *testing.T) {
	t.Setenv("TWITTERVIEWER_API_KEY", "")
	t.Setenv("TWITTERVIEWER_BASE_URL", "")
	if _, err := NewClient(); !errors.Is(err, ErrMissingAPIKey) {
		t.Errorf("err = %v", err)
	}
	if DefaultTimeout != 90*time.Second {
		t.Errorf("DefaultTimeout = %v", DefaultTimeout)
	}
	client, err := NewClient(WithAPIKey("k"))
	if err != nil || client.baseURL != DefaultBaseURL || client.timeout != DefaultTimeout || client.maxRetries != DefaultMaxRetries {
		t.Errorf("defaults = %+v, %v", client, err)
	}
	t.Setenv("TWITTERVIEWER_API_KEY", "env-key")
	t.Setenv("TWITTERVIEWER_BASE_URL", "http://localhost:3400/")
	client, err = NewClient(WithMaxRetries(-1))
	if err != nil || client.apiKey != "env-key" || client.baseURL != "http://localhost:3400" || client.maxRetries != 0 {
		t.Errorf("env = %+v, %v", client, err)
	}
	if _, err := NewClient(WithBaseURL("localhost:3400")); err == nil {
		t.Error("relative base URL accepted")
	}
}
