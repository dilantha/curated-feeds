package feeds

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
)

const UserAgent = "CuratedFeeds/0.1 (RSS health checker)"

type Health struct {
	Title      string `json:"title"`
	URL        string `json:"url"`
	Status     string `json:"status"`
	FinalURL   string `json:"final_url,omitempty"`
	LastPost   string `json:"last_post,omitempty"`
	Detail     string `json:"detail,omitempty"`
	Redirected bool   `json:"redirected,omitempty"`
}

func CheckFeed(ctx context.Context, client *http.Client, f Feed, now time.Time) Health {
	h := Health{Title: f.Title, URL: f.Feed, Status: "failed"}
	// Bound the entire operation, including retries and a slow response body.
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	for attempt := 0; attempt < 3; attempt++ {
		req, e := http.NewRequestWithContext(ctx, http.MethodGet, f.Feed, nil)
		if e != nil {
			h.Detail = e.Error()
			return h
		}
		req.Header.Set("User-Agent", UserAgent)
		resp, e := client.Do(req)
		retry := false
		if e != nil {
			h.Detail = e.Error()
			retry = true
		} else {
			h.FinalURL = resp.Request.URL.String()
			h.Redirected = h.FinalURL != f.Feed
			if resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 429 {
				resp.Body.Close()
				h.Status = "blocked"
				h.Detail = fmt.Sprintf("HTTP %d", resp.StatusCode)
				return h
			}
			if resp.StatusCode != 200 {
				resp.Body.Close()
				h.Detail = fmt.Sprintf("HTTP %d", resp.StatusCode)
				retry = resp.StatusCode >= 500
			} else {
				const limit = 16 << 20
				data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
				resp.Body.Close()
				if err != nil {
					h.Detail = err.Error()
					retry = true
				} else if len(data) > limit {
					h.Detail = "feed exceeds 16 MiB limit"
					return h
				} else {
					parsed, err := gofeed.NewParser().ParseString(string(data))
					if err != nil {
						h.Detail = "invalid RSS, Atom or JSON feed: " + err.Error()
						return h
					}
					var latest time.Time
					for _, item := range parsed.Items {
						d := item.PublishedParsed
						if d == nil {
							d = item.UpdatedParsed
						}
						if d != nil && d.After(latest) {
							latest = *d
						}
					}
					if !latest.IsZero() {
						h.LastPost = latest.UTC().Format(time.RFC3339)
					}
					h.Detail = ""
					h.Status = "ok"
					if h.Redirected {
						h.Status = "redirected"
					}
					if latest.IsZero() {
						h.Detail = "no dated posts; freshness unknown"
					} else if latest.Before(now.AddDate(-1, 0, 0)) && !f.AllowStale {
						h.Status = "stale"
					}
					return h
				}
			}
		}
		if !retry || attempt == 2 {
			return h
		}
		select {
		case <-ctx.Done():
			h.Detail = ctx.Err().Error()
			return h
		case <-time.After(time.Duration(attempt+1) * time.Second):
		}
	}
	return h
}
func Check(ctx context.Context, topics []Topic) []Health {
	var items []Feed
	for _, t := range topics {
		for _, g := range t.Groups {
			items = append(items, g.Feeds...)
		}
	}
	results := make([]Health, len(items))
	jobs := make(chan int)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 15 * time.Second}
	now := time.Now()
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = CheckFeed(ctx, client, items[i], now)
			}
		}()
	}
	for i := range items {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return results
}
