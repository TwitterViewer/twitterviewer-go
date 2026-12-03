package twitterviewer

import (
	"net/url"
	"strconv"
)

// Scope selects what a post link returns.
type Scope string

// Scopes. The default is [ScopeThread].
const (
	ScopeThread       Scope = "thread"       // the author's connected posts
	ScopePost         Scope = "post"         // only the linked post
	ScopeConversation Scope = "conversation" // the thread and the first page of replies
)

// Format is an output format.
type Format string

// Formats.
const (
	FormatJSON     Format = "json"
	FormatMarkdown Format = "markdown"
	FormatObsidian Format = "obsidian"
	FormatText     Format = "text"
	FormatPDF      Format = "pdf"
)

// Stats selects which posts show engagement numbers in rendered documents.
type Stats string

// Stats modes. The default is [StatsAll].
const (
	StatsAll  Stats = "all"
	StatsRoot Stats = "root"
	StatsOff  Stats = "off"
)

// Paper is a PDF page size.
type Paper string

// Paper sizes. The default is [PaperA4].
const (
	PaperA4     Paper = "a4"
	PaperLetter Paper = "letter"
)

// ConvertParams are the parameters of a conversion. Zero values are not sent, so
// the server default applies.
type ConvertParams struct {
	// URL is an x.com or twitter.com post or profile link, or an "@handle".
	URL    string `json:"url"`
	Scope  Scope  `json:"scope,omitempty"`
	Format Format `json:"format,omitempty"`
	Stats  Stats  `json:"stats,omitempty"`
	// Max is the number of recent posts of a profile link: 1 to 200, default 20.
	Max int `json:"max,omitempty"`
	// Replies includes the account's replies (profile links only).
	Replies bool `json:"replies,omitempty"`
	// Reposts includes reposts (profile links only).
	Reposts bool `json:"reposts,omitempty"`
	// Paper is used with [FormatPDF].
	Paper Paper `json:"paper,omitempty"`
}

// SwapParams are the optional parameters of [Client.SwapProfile] and
// [Client.SwapPost]. See [ConvertParams] for the meaning of the fields. The
// default Format is [FormatMarkdown].
type SwapParams struct {
	Scope   Scope
	Format  Format
	Stats   Stats
	Max     int
	Replies bool
	Reposts bool
	Paper   Paper
}

// RepliesParams are the parameters of [Client.Replies].
type RepliesParams struct {
	// URL is a link to an X post.
	URL string
	// Max is the number of replies: 1 to 100, default 20.
	Max int
}

func (p ConvertParams) query() url.Values {
	q := url.Values{}
	setString(q, "url", p.URL)
	setString(q, "scope", string(p.Scope))
	setString(q, "format", string(p.Format))
	setString(q, "stats", string(p.Stats))
	setInt(q, "max", p.Max)
	setBool(q, "replies", p.Replies)
	setBool(q, "reposts", p.Reposts)
	setString(q, "paper", string(p.Paper))
	return q
}

func setString(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func setInt(q url.Values, key string, value int) {
	if value != 0 {
		q.Set(key, strconv.Itoa(value))
	}
}

func setBool(q url.Values, key string, value bool) {
	if value {
		q.Set(key, "true")
	}
}
