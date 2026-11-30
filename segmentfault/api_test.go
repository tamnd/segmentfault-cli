package segmentfault_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/segmentfault-cli/segmentfault"
)

// apiResponse builds a standard SegmentFault API envelope.
func apiResponse(rows any, count, pageCount int) []byte {
	rawRows, _ := json.Marshal(rows)
	env := map[string]any{
		"status":  0,
		"message": "success",
		"data": map[string]any{
			"rows":      json.RawMessage(rawRows),
			"count":     count,
			"pageCount": pageCount,
		},
	}
	b, _ := json.Marshal(env)
	return b
}

func TestArticles(t *testing.T) {
	rows := []map[string]any{
		{
			"id":            "1190000001",
			"title":         "深入理解 Go GC",
			"url":           "https://segmentfault.com/a/1190000001",
			"tags":          []map[string]any{{"name": "go"}, {"name": "gc"}},
			"user":          map[string]any{"username": "devguru", "name": "Dev Guru"},
			"read_count":    int64(8900),
			"votes":         67,
			"comment_count": 4,
			"created_at":    "2023-11-01T00:00:00+08:00",
		},
		{
			"id":            "1190000002",
			"title":         "Kubernetes 入门",
			"url":           "https://segmentfault.com/a/1190000002",
			"tags":          []map[string]any{{"name": "kubernetes"}},
			"user":          map[string]any{"username": "k8suser", "name": "K8s User"},
			"read_count":    int64(3200),
			"votes":         23,
			"comment_count": 1,
			"created_at":    "2023-10-15T00:00:00+08:00",
		},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(apiResponse(rows, 2, 1))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	arts, err := c.Articles(context.Background(), "newest", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(arts) != 2 {
		t.Fatalf("want 2 articles, got %d", len(arts))
	}
	if arts[0].Title != "深入理解 Go GC" {
		t.Errorf("first title = %q", arts[0].Title)
	}
	if arts[0].Author != "devguru" {
		t.Errorf("first author = %q", arts[0].Author)
	}
	if arts[0].ViewCount != 8900 {
		t.Errorf("first view_count = %d, want 8900", arts[0].ViewCount)
	}
	if arts[0].VoteCount != 67 {
		t.Errorf("first vote_count = %d, want 67", arts[0].VoteCount)
	}
	if len(arts[0].Tags) != 2 || arts[0].Tags[0] != "go" {
		t.Errorf("first tags = %v", arts[0].Tags)
	}
	if arts[0].Rank != 1 {
		t.Errorf("first rank = %d, want 1", arts[0].Rank)
	}
	if arts[1].Rank != 2 {
		t.Errorf("second rank = %d, want 2", arts[1].Rank)
	}
}

func TestArticlesLimit(t *testing.T) {
	rows := []map[string]any{
		{"id": "1190000003", "title": "A", "user": map[string]any{}, "read_count": int64(1), "votes": 0},
		{"id": "1190000004", "title": "B", "user": map[string]any{}, "read_count": int64(1), "votes": 0},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(apiResponse(rows, 2, 1))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	arts, err := c.Articles(context.Background(), "newest", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(arts) != 1 {
		t.Fatalf("want 1 article (limit=1), got %d", len(arts))
	}
}

func TestSearch(t *testing.T) {
	rows := []map[string]any{
		{
			"id":          "1010000005",
			"title":       "golang channel 的使用",
			"url":         "https://segmentfault.com/q/1010000005",
			"user":        map[string]any{"username": "zhangsan", "name": "张三"},
			"result_type": "question",
			"votes":       10,
			"view_count":  int64(500),
			"created_at":  "2024-01-01T00:00:00+08:00",
		},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "" {
			t.Error("missing q param")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(apiResponse(rows, 1, 1))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Search(context.Background(), "golang+channel", "", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("want 1 result, got %d", len(results))
	}
	if results[0].Title != "golang channel 的使用" {
		t.Errorf("title = %q", results[0].Title)
	}
	if results[0].ResultType != "question" {
		t.Errorf("result_type = %q", results[0].ResultType)
	}
	if results[0].Author != "zhangsan" {
		t.Errorf("author = %q", results[0].Author)
	}
}

func TestTags(t *testing.T) {
	rows := []map[string]any{
		{
			"slug":           "go",
			"name":           "Go",
			"description":    "Go 语言",
			"question_count": int64(45000),
			"follower_count": int64(98000),
		},
		{
			"slug":           "python",
			"name":           "Python",
			"description":    "Python 语言",
			"question_count": int64(60000),
			"follower_count": int64(160000),
		},
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("type"); got != "hot" {
			t.Errorf("type param = %q, want hot", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(apiResponse(rows, 2, 1))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	tags, err := c.Tags(context.Background(), "hot", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 {
		t.Fatalf("want 2 tags, got %d", len(tags))
	}
	if tags[0].Slug != "go" {
		t.Errorf("first slug = %q", tags[0].Slug)
	}
	if tags[0].QuestionCount != 45000 {
		t.Errorf("question_count = %d", tags[0].QuestionCount)
	}
	if tags[0].FollowerCount != 98000 {
		t.Errorf("follower_count = %d", tags[0].FollowerCount)
	}
	if tags[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", tags[0].Rank)
	}
}

func TestUser(t *testing.T) {
	profile := map[string]any{
		"username":        "devguru",
		"name":            "Dev Guru",
		"avatar_256":      "https://avatar.example.com/devguru.png",
		"signature":       "I love Go",
		"url":             "https://segmentfault.com/u/devguru",
		"reputation":      int64(9500),
		"questions_count": 10,
		"article_count":   25,
		"answers_count":   120,
		"follower_count":  int64(3000),
		"created_at":      "2018-03-01T00:00:00+08:00",
	}
	env := map[string]any{
		"status":  0,
		"message": "success",
		"data":    profile,
	}
	body, _ := json.Marshal(env)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	u, err := c.User(context.Background(), "devguru")
	if err != nil {
		t.Fatal(err)
	}
	if u.Username != "devguru" {
		t.Errorf("username = %q", u.Username)
	}
	if u.Name != "Dev Guru" {
		t.Errorf("name = %q", u.Name)
	}
	if u.Reputation != 9500 {
		t.Errorf("reputation = %d", u.Reputation)
	}
	if u.ArticleCount != 25 {
		t.Errorf("article_count = %d", u.ArticleCount)
	}
	if u.FollowerCount != 3000 {
		t.Errorf("follower_count = %d", u.FollowerCount)
	}
}

func TestAPIErrorHandled(t *testing.T) {
	body := []byte(`{"status":1,"message":"not found","data":{}}`)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Articles(context.Background(), "newest", 1, 0)
	if err == nil {
		t.Fatal("expected error for API status=1, got nil")
	}
}

func TestSearchQueryParam(t *testing.T) {
	var gotQuery string
	rows := []map[string]any{}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		w.Write(apiResponse(rows, 0, 0))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	c.Search(context.Background(), "kubernetes", "article", 1, 0)
	if gotQuery == "" {
		t.Fatal("no query received")
	}
	if q := gotQuery; len(q) == 0 {
		t.Error("empty query string")
	}
}

func newAPITestClient(ts *httptest.Server) *segmentfault.Client {
	cfg := segmentfault.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return segmentfault.NewClient(cfg)
}
