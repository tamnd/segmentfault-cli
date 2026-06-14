package segmentfault

// Question is a single Q&A entry from SegmentFault.
type Question struct {
	Rank      int      `json:"rank"         csv:"rank"         tsv:"rank"`
	ID        int64    `json:"id"           csv:"id"           tsv:"id"`
	Title     string   `json:"title"        csv:"title"        tsv:"title"`
	Tags      []string `json:"tags"         csv:"tags"         tsv:"tags"`
	Answers   int      `json:"answers"      csv:"answers"      tsv:"answers"`
	Views     int      `json:"views"        csv:"views"        tsv:"views"`
	Votes     int      `json:"votes"        csv:"votes"        tsv:"votes"`
	Created   int64    `json:"created"      csv:"created"      tsv:"created"`
	URL       string   `json:"url"          csv:"url"          tsv:"url"`
}
