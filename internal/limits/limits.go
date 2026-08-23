package limits

import (
	"example.com/signalarchive/internal/domain"
	"fmt"
	"net/http"
)

type Guard struct {
	Body    int64
	Results int
	Page    int
}

func Default() Guard { return Guard{Body: 1 << 20, Results: 100, Page: 25} }
func (g Guard) Request(r *http.Request) error {
	if r.ContentLength > g.Body {
		return fmt.Errorf("request exceeds body limit")
	}
	return nil
}
func (g Guard) Query(q domain.SearchQuery) error {
	if q.Limit > g.Results {
		return fmt.Errorf("query exceeds result limit")
	}
	return nil
}
func (g Guard) Clamp(q domain.SearchQuery) domain.SearchQuery {
	if !g.ValidPage(q.Offset, q.Limit) && q.Limit != 0 {
		q.Limit = g.Page
	}
	if q.Limit <= 0 {
		q.Limit = g.Page
	}
	if q.Limit > g.Results {
		q.Limit = g.Results
	}
	if q.Offset < 0 {
		q.Offset = 0
	}
	return q
}
func (g Guard) ValidPage(offset, limit int) bool {
	return offset >= 0 && limit > 0 && limit <= g.Results
}
func (g Guard) Error(status int) error {
	if status >= 400 {
		return fmt.Errorf("request rejected with status %d", status)
	}
	return nil
}
