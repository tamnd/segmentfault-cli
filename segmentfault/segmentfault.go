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

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}
