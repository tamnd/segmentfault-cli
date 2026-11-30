package segmentfault

// Question is a single Q&A entry from SegmentFault.
type Question struct {
	Rank      int      `json:"rank"`
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Tags      []string `json:"tags"`
	Answers   int      `json:"answers"`
	Views     int      `json:"views"`
	Votes     int      `json:"votes"`
	Created   int64    `json:"created"`
	URL       string   `json:"url"`
}

// Article is a blog article from SegmentFault.
type Article struct {
	Rank         int      `json:"rank"`
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Author       string   `json:"author"`
	AuthorName   string   `json:"author_name"`
	Tags         []string `json:"tags"`
	ViewCount    int64    `json:"view_count"`
	VoteCount    int      `json:"vote_count"`
	CommentCount int      `json:"comment_count"`
	CreatedAt    string   `json:"created_at"`
	URL          string   `json:"url"`
}

// SearchResult is one item returned by the search API.
type SearchResult struct {
	Rank        int    `json:"rank"`
	ID          string `json:"id"`
	Title       string `json:"title"`
	Author      string `json:"author"`
	AuthorName  string `json:"author_name"`
	ResultType  string `json:"result_type"`
	VoteCount   int    `json:"vote_count"`
	ViewCount   int64  `json:"view_count"`
	CreatedAt   string `json:"created_at"`
	URL         string `json:"url"`
}

// Tag is a topic tag from SegmentFault.
type Tag struct {
	Rank          int    `json:"rank"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	QuestionCount int64  `json:"question_count"`
	FollowerCount int64  `json:"follower_count"`
	URL           string `json:"url"`
}

// User is a SegmentFault user profile.
type User struct {
	Username      string `json:"username"`
	Name          string `json:"name"`
	Avatar        string `json:"avatar"`
	Bio           string `json:"bio"`
	Website       string `json:"website"`
	Reputation    int64  `json:"reputation"`
	QuestionCount int    `json:"question_count"`
	ArticleCount  int    `json:"article_count"`
	AnswerCount   int    `json:"answer_count"`
	FollowerCount int64  `json:"follower_count"`
	CreatedAt     string `json:"created_at"`
	URL           string `json:"url"`
}
