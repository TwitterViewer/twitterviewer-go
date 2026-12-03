package twitterviewer

import "time"

// Pointer fields are nil when X does not report the value. Optional strings are
// empty when absent.

// UserLite is the author information attached to every post.
type UserLite struct {
	ID string `json:"id"`
	// Handle is the username without "@".
	Handle    string `json:"handle"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatarUrl"`
	Verified  bool   `json:"verified"`
	// VerifiedType is "blue", "business", "government" or empty.
	VerifiedType string `json:"verifiedType"`
	Protected    bool   `json:"protected"`
}

// User is a profile. The fields beyond [UserLite] are set only for a full profile;
// see [User.IsFullProfile].
type User struct {
	UserLite
	BannerURL      string     `json:"bannerUrl"`
	Bio            string     `json:"bio"`
	Location       string     `json:"location"`
	Website        string     `json:"website"`
	Followers      *int       `json:"followers"`
	Following      *int       `json:"following"`
	PostsCount     *int       `json:"postsCount"`
	LikesCount     *int       `json:"likesCount"`
	MediaCount     *int       `json:"mediaCount"`
	CreatedAt      *time.Time `json:"createdAt"`
	PinnedTweetIDs []string   `json:"pinnedTweetIds"`
}

// IsFullProfile reports whether the full profile was available. When false, only
// the embedded [UserLite] fields are set.
func (u User) IsFullProfile() bool { return u.PinnedTweetIDs != nil }

// VideoVariant is one encoding of a video.
type VideoVariant struct {
	URL         string   `json:"url"`
	ContentType string   `json:"contentType"`
	Bitrate     *float64 `json:"bitrate"`
	Width       *int     `json:"width"`
	Height      *int     `json:"height"`
}

// Media is a photo, video or GIF.
type Media struct {
	ID string `json:"id"`
	// Kind is "photo", "video" or "gif".
	Kind string `json:"kind"`
	// URL is the photo address, or the cover image of a video or GIF.
	URL        string         `json:"url"`
	Width      *int           `json:"width"`
	Height     *int           `json:"height"`
	AltText    string         `json:"altText"`
	DurationMs *float64       `json:"durationMs"`
	Variants   []VideoVariant `json:"variants"`
}

// Article is a long-form post.
type Article struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Markdown is the body, or the preview text when the body is not available.
	Markdown string `json:"markdown"`
	CoverURL string `json:"coverUrl"`
	URL      string `json:"url"`
}

// PollOption is one choice of a poll.
type PollOption struct {
	Label string `json:"label"`
	Votes *int   `json:"votes"`
}

// Poll is a poll attached to a post.
type Poll struct {
	Options    []PollOption `json:"options"`
	TotalVotes *int         `json:"totalVotes"`
	EndsAt     *time.Time   `json:"endsAt"`
	Ended      bool         `json:"ended"`
}

// Card is a link preview.
type Card struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	ImageURL    string `json:"imageUrl"`
}

// ReplyTarget identifies the post being replied to.
type ReplyTarget struct {
	TweetID string `json:"tweetId"`
	Handle  string `json:"handle"`
}

// Tweet is a post.
type Tweet struct {
	ID             string       `json:"id"`
	URL            string       `json:"url"`
	Author         UserLite     `json:"author"`
	Text           string       `json:"text"`
	Lang           string       `json:"lang"`
	CreatedAt      time.Time    `json:"createdAt"`
	ReplyCount     *int         `json:"replyCount"`
	RepostCount    *int         `json:"repostCount"`
	LikeCount      *int         `json:"likeCount"`
	QuoteCount     *int         `json:"quoteCount"`
	BookmarkCount  *int         `json:"bookmarkCount"`
	ViewCount      *int         `json:"viewCount"`
	Media          []Media      `json:"media"`
	Quoted         *Tweet       `json:"quoted"`
	RepostedBy     *UserLite    `json:"repostedBy"`
	InReplyTo      *ReplyTarget `json:"inReplyTo"`
	ConversationID string       `json:"conversationId"`
	Pinned         bool         `json:"pinned"`
	Article        *Article     `json:"article,omitempty"`
	Poll           *Poll        `json:"poll,omitempty"`
	Card           *Card        `json:"card,omitempty"`
	CommunityNote  string       `json:"communityNote,omitempty"`
	Sensitive      bool         `json:"sensitive,omitempty"`
}

// Credits is what a call cost. 1 credit is 1 post returned.
type Credits struct {
	Charged   int `json:"charged"`
	Remaining int `json:"remaining"`
}

// ConvertResult is a converted post, thread, conversation or profile.
type ConvertResult struct {
	// Kind is "post", "thread", "conversation" or "profile".
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	SourceURL string `json:"sourceUrl"`
	Author    User   `json:"author"`
	// Markdown is Obsidian Markdown when the format is [FormatObsidian].
	Markdown string  `json:"markdown"`
	Text     string  `json:"text"`
	Posts    []Tweet `json:"posts"`
	// Replies is filled only for [ScopeConversation].
	Replies []Tweet `json:"replies"`
	// PostsReturned counts posts, replies and quoted posts: the credit cost of a
	// first request.
	PostsReturned int     `json:"postsReturned"`
	WordCount     int     `json:"wordCount"`
	Credits       Credits `json:"credits"`
	// RateLimitRemaining is the number of requests left in the current minute, or nil
	// for accounts without a limit.
	RateLimitRemaining *int `json:"-"`
}

// RepliesResult holds the replies under a post.
type RepliesResult struct {
	SourceURL string  `json:"sourceUrl"`
	Replies   []Tweet `json:"replies"`
	// PostsReturned equals len(Replies). Quoted posts are not counted but are charged.
	PostsReturned      int     `json:"postsReturned"`
	Credits            Credits `json:"credits"`
	RateLimitRemaining *int    `json:"-"`
}

// PlanCredits are the monthly subscription credits.
type PlanCredits struct {
	Remaining int        `json:"remaining"`
	Granted   int        `json:"granted"`
	ExpiresAt *time.Time `json:"expiresAt"`
}

// PurchasedCredits never expire and include the sign-up credits.
type PurchasedCredits struct {
	Remaining int `json:"remaining"`
}

// CreditBalance is the credit balance of the account.
type CreditBalance struct {
	Total              int              `json:"total"`
	Unlimited          bool             `json:"unlimited"`
	Plan               PlanCredits      `json:"plan"`
	Purchased          PurchasedCredits `json:"purchased"`
	RateLimitRemaining *int             `json:"-"`
}
