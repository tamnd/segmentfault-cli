// Package segmentfault scrapes the SegmentFault Q&A community.
package segmentfault

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// Config controls the HTTP client behaviour.
type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://segmentfault.com",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: "segmentfault-cli/0.1 (github.com/tamnd/segmentfault-cli)",
	}
}

// Client fetches SegmentFault data.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient creates a Client from cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

var nextDataRe = regexp.MustCompile(`<script[^>]*id="__NEXT_DATA__"[^>]*>(.+?)</script>`)

type pageData struct {
	Props struct {
		PageProps struct {
			InitialState struct {
				QuestionList struct {
					QuestionList struct {
						Rows      []rawQuestion `json:"rows"`
						HasMore   bool          `json:"hasMore"`
						TotalPage int           `json:"total_page"`
					} `json:"questionList"`
				} `json:"questionList"`
			} `json:"initialState"`
		} `json:"pageProps"`
	} `json:"props"`
}

type rawQuestion struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	Tags         []rawTag  `json:"tags"`
	AnswersCount *int      `json:"answers_count"`
	ViewCount    *int      `json:"view_count"`
	VoteCount    *int      `json:"vote_count"`
	Created      int64     `json:"created"`
}

type rawTag struct {
	Name string `json:"name"`
}

func intVal(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// Questions fetches questions sorted by sort (newest|votes|unanswered).
func (c *Client) Questions(ctx context.Context, sort string, pages, limit int) ([]Question, error) {
	if sort == "" {
		sort = "newest"
	}
	if pages <= 0 {
		pages = 1
	}
	var all []Question
	rank := 1
	for page := 1; page <= pages; page++ {
		path := fmt.Sprintf("/questions?sort=%s&page=%d", sort, page)
		body, err := c.fetch(ctx, path)
		if err != nil {
			return nil, err
		}
		m := nextDataRe.FindSubmatch(body)
		if m == nil {
			return nil, fmt.Errorf("could not find __NEXT_DATA__ on page %d", page)
		}
		var pd pageData
		if err := json.Unmarshal(m[1], &pd); err != nil {
			return nil, fmt.Errorf("parsing page %d: %w", page, err)
		}
		ql := pd.Props.PageProps.InitialState.QuestionList.QuestionList
		for _, rq := range ql.Rows {
			tags := make([]string, len(rq.Tags))
			for i, t := range rq.Tags {
				tags[i] = t.Name
			}
			all = append(all, Question{
				Rank:    rank,
				ID:      rq.ID,
				Title:   strings.TrimSpace(rq.Title),
				Tags:    tags,
				Answers: intVal(rq.AnswersCount),
				Views:   intVal(rq.ViewCount),
				Votes:   intVal(rq.VoteCount),
				Created: rq.Created,
				URL:     c.cfg.BaseURL + rq.URL,
			})
			rank++
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if !ql.HasMore || page >= ql.TotalPage {
			break
		}
	}
	return all, nil
}

func (c *Client) fetch(ctx context.Context, path string) ([]byte, error) {
	url := c.cfg.BaseURL + path
	var last error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		c.pace()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.cfg.UserAgent)
		resp, err := c.http.Do(req)
		if err != nil {
			last = err
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			last = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
		}
		return io.ReadAll(resp.Body)
	}
	return nil, fmt.Errorf("all retries failed for %s: %w", url, last)
}

// apiResp is the common envelope for SegmentFault JSON API responses.
type apiResp struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Rows      json.RawMessage `json:"rows"`
		Count     int             `json:"count"`
		PageCount int             `json:"pageCount"`
	} `json:"data"`
}

type rawArticle struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	URL          string   `json:"url"`
	Tags         []rawTag `json:"tags"`
	User         rawUser  `json:"user"`
	ReadCount    int64    `json:"read_count"`
	ViewCount    int64    `json:"view_count"`
	Votes        int      `json:"votes"`
	CommentCount int      `json:"comment_count"`
	CreatedAt    string   `json:"created_at"`
}

type rawSearchRow struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	URL         string  `json:"url"`
	User        rawUser `json:"user"`
	ResultType  string  `json:"result_type"`
	Votes       int     `json:"votes"`
	ViewCount   int64   `json:"view_count"`
	CreatedAt   string  `json:"created_at"`
}

type rawTagRow struct {
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	QuestionCount int64  `json:"question_count"`
	FollowerCount int64  `json:"follower_count"`
}

type rawUser struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar_256"`
}

type rawUserProfile struct {
	Username      string `json:"username"`
	Name          string `json:"name"`
	Avatar        string `json:"avatar_256"`
	Signature     string `json:"signature"`
	Website       string `json:"url"`
	Reputation    int64  `json:"reputation"`
	QuestionCount int    `json:"questions_count"`
	ArticleCount  int    `json:"article_count"`
	AnswerCount   int    `json:"answers_count"`
	FollowerCount int64  `json:"follower_count"`
	CreatedAt     string `json:"created_at"`
}

func (c *Client) apiGet(ctx context.Context, path string) (*apiResp, error) {
	body, err := c.fetch(ctx, path)
	if err != nil {
		return nil, err
	}
	var resp apiResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("parse API response: %w", err)
	}
	if resp.Status != 0 {
		return nil, fmt.Errorf("API error %d: %s", resp.Status, resp.Message)
	}
	return &resp, nil
}

// Articles fetches articles sorted by sort (newest|votes|hot|activity).
func (c *Client) Articles(ctx context.Context, sort string, pages, limit int) ([]Article, error) {
	if sort == "" {
		sort = "newest"
	}
	if pages <= 0 {
		pages = 1
	}
	var all []Article
	rank := 1
	for page := 1; page <= pages; page++ {
		path := fmt.Sprintf("/api/articles?sort=%s&page=%d&limit=20", sort, page)
		resp, err := c.apiGet(ctx, path)
		if err != nil {
			return nil, err
		}
		var rows []rawArticle
		if err := json.Unmarshal(resp.Data.Rows, &rows); err != nil {
			return nil, fmt.Errorf("parse articles page %d: %w", page, err)
		}
		for _, ra := range rows {
			views := ra.ReadCount
			if views == 0 {
				views = ra.ViewCount
			}
			tags := make([]string, len(ra.Tags))
			for i, t := range ra.Tags {
				tags[i] = t.Name
			}
			u := ra.URL
			if u == "" {
				u = c.cfg.BaseURL + "/a/" + ra.ID
			}
			all = append(all, Article{
				Rank:         rank,
				ID:           ra.ID,
				Title:        strings.TrimSpace(ra.Title),
				Author:       ra.User.Username,
				AuthorName:   ra.User.Name,
				Tags:         tags,
				ViewCount:    views,
				VoteCount:    ra.Votes,
				CommentCount: ra.CommentCount,
				CreatedAt:    ra.CreatedAt,
				URL:          u,
			})
			rank++
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if len(rows) == 0 || (resp.Data.PageCount > 0 && page >= resp.Data.PageCount) {
			break
		}
	}
	return all, nil
}

// Search queries SegmentFault for content matching q.
func (c *Client) Search(ctx context.Context, q, searchType string, pages, limit int) ([]SearchResult, error) {
	if pages <= 0 {
		pages = 1
	}
	var all []SearchResult
	rank := 1
	for page := 1; page <= pages; page++ {
		path := fmt.Sprintf("/api/search?q=%s&page=%d&limit=20", q, page)
		if searchType != "" {
			path += "&type=" + searchType
		}
		resp, err := c.apiGet(ctx, path)
		if err != nil {
			return nil, err
		}
		var rows []rawSearchRow
		if err := json.Unmarshal(resp.Data.Rows, &rows); err != nil {
			return nil, fmt.Errorf("parse search page %d: %w", page, err)
		}
		for _, rs := range rows {
			all = append(all, SearchResult{
				Rank:       rank,
				ID:         rs.ID,
				Title:      strings.TrimSpace(rs.Title),
				Author:     rs.User.Username,
				AuthorName: rs.User.Name,
				ResultType: rs.ResultType,
				VoteCount:  rs.Votes,
				ViewCount:  rs.ViewCount,
				CreatedAt:  rs.CreatedAt,
				URL:        rs.URL,
			})
			rank++
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if len(rows) == 0 || (resp.Data.PageCount > 0 && page >= resp.Data.PageCount) {
			break
		}
	}
	return all, nil
}

// Tags fetches the tag listing sorted by tagType (hot|new|name).
func (c *Client) Tags(ctx context.Context, tagType string, pages, limit int) ([]Tag, error) {
	if tagType == "" {
		tagType = "hot"
	}
	if pages <= 0 {
		pages = 1
	}
	var all []Tag
	rank := 1
	for page := 1; page <= pages; page++ {
		path := fmt.Sprintf("/api/tags?type=%s&page=%d&limit=20", tagType, page)
		resp, err := c.apiGet(ctx, path)
		if err != nil {
			return nil, err
		}
		var rows []rawTagRow
		if err := json.Unmarshal(resp.Data.Rows, &rows); err != nil {
			return nil, fmt.Errorf("parse tags page %d: %w", page, err)
		}
		for _, rt := range rows {
			all = append(all, Tag{
				Rank:          rank,
				Slug:          rt.Slug,
				Name:          rt.Name,
				Description:   rt.Description,
				QuestionCount: rt.QuestionCount,
				FollowerCount: rt.FollowerCount,
				URL:           c.cfg.BaseURL + "/t/" + rt.Slug,
			})
			rank++
			if limit > 0 && len(all) >= limit {
				return all, nil
			}
		}
		if len(rows) == 0 || (resp.Data.PageCount > 0 && page >= resp.Data.PageCount) {
			break
		}
	}
	return all, nil
}

// User fetches a single user profile by username.
func (c *Client) User(ctx context.Context, username string) (*User, error) {
	path := "/api/users/" + username
	body, err := c.fetch(ctx, path)
	if err != nil {
		return nil, err
	}
	var env struct {
		Status  int            `json:"status"`
		Message string         `json:"message"`
		Data    rawUserProfile `json:"data"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("parse user response: %w", err)
	}
	if env.Status != 0 {
		return nil, fmt.Errorf("API error %d: %s", env.Status, env.Message)
	}
	p := env.Data
	return &User{
		Username:      p.Username,
		Name:          p.Name,
		Avatar:        p.Avatar,
		Bio:           p.Signature,
		Website:       p.Website,
		Reputation:    p.Reputation,
		QuestionCount: p.QuestionCount,
		ArticleCount:  p.ArticleCount,
		AnswerCount:   p.AnswerCount,
		FollowerCount: p.FollowerCount,
		CreatedAt:     p.CreatedAt,
		URL:           c.cfg.BaseURL + "/u/" + p.Username,
	}, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}
