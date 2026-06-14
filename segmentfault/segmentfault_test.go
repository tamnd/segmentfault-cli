package segmentfault_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/segmentfault-cli/segmentfault"
)

func fakeQuestionsPage(sort string, page int, hasMore bool) string {
	rows := []map[string]any{
		{"id": 1001, "title": "如何学习Go语言?", "url": "/q/1001", "tags": []map[string]any{{"name": "go"}}, "answers_count": 3, "view_count": 100, "vote_count": 5, "created": 1700000000},
		{"id": 1002, "title": "Python vs Java", "url": "/q/1002", "tags": []map[string]any{{"name": "python"}, {"name": "java"}}, "answers_count": 7, "view_count": 200, "vote_count": 12, "created": 1700000100},
	}
	data := map[string]any{
		"props": map[string]any{
			"pageProps": map[string]any{
				"initialState": map[string]any{
					"questionList": map[string]any{
						"questionList": map[string]any{
							"rows":       rows,
							"hasMore":    hasMore,
							"total_page": 3,
							"page":       page,
						},
					},
				},
			},
		},
	}
	b, _ := json.Marshal(data)
	return fmt.Sprintf(`<html><body><script id="__NEXT_DATA__" type="application/json">%s</script></body></html>`, b)
}

func newTestClient(ts *httptest.Server) *segmentfault.Client {
	cfg := segmentfault.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return segmentfault.NewClient(cfg)
}

func TestQuestions(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fakeQuestionsPage("newest", 1, true)))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	qs, err := c.Questions(context.Background(), "newest", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != 2 {
		t.Fatalf("want 2 questions, got %d", len(qs))
	}
	if qs[0].Title != "如何学习Go语言?" {
		t.Errorf("first title = %q", qs[0].Title)
	}
	if len(qs[0].Tags) != 1 || qs[0].Tags[0] != "go" {
		t.Errorf("first tags = %v, want [go]", qs[0].Tags)
	}
	if qs[0].Answers != 3 {
		t.Errorf("first answers = %d, want 3", qs[0].Answers)
	}
}
