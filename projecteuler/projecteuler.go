// Package projecteuler is the library behind the euler command line:
// the HTTP client, HTML parsers, and typed data models for projecteuler.net.
//
// Project Euler problems are publicly accessible via the site's HTML pages.
// This package fetches problem statements, lists from the archives and recent
// pages, and implements client-side search by keyword matching against fetched
// problem titles.
package projecteuler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Host is the site this client talks to.
const Host = "projecteuler.net"

// BaseURL is the root every request is built from.
const BaseURL = "https://" + Host

// DefaultUserAgent is the User-Agent sent with every request.
const DefaultUserAgent = "Mozilla/5.0 (X11; Linux x86_64; rv:120.0) Gecko/20100101 Firefox/120.0"

// ErrNotFound is returned when the requested problem does not exist.
var ErrNotFound = errors.New("euler: problem not found")

// ErrBlocked is returned when the site's security check blocks the request.
var ErrBlocked = errors.New("euler: request blocked by site security check")

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults for polite scraping.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      time.Second,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to projecteuler.net over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// GetProblem fetches a single problem by its numeric ID.
func (c *Client) GetProblem(ctx context.Context, id int) (*ProblemDetail, error) {
	u := fmt.Sprintf("%s/problem=%d", c.cfg.BaseURL, id)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseProblem(body, id, u)
}

// ListRecent fetches the 10 most recently added problems from /recent.
func (c *Client) ListRecent(ctx context.Context) ([]Problem, error) {
	body, err := c.get(ctx, c.cfg.BaseURL+"/recent")
	if err != nil {
		return nil, err
	}
	return parseRecent(body)
}

// ListPage fetches one archives page (1=problems 1-100, 2=101-200, etc.).
func (c *Client) ListPage(ctx context.Context, page int) ([]Problem, error) {
	u := fmt.Sprintf("%s/archives;%d", c.cfg.BaseURL, page)
	body, err := c.get(ctx, u)
	if err != nil {
		return nil, err
	}
	return parseArchives(body)
}

// Search fetches archive pages and returns problems whose titles match all query words.
func (c *Client) Search(ctx context.Context, query string, limit, maxPages int) ([]Problem, error) {
	words := strings.Fields(strings.ToLower(query))
	if len(words) == 0 {
		return nil, nil
	}
	var out []Problem
	for page := 1; page <= maxPages; page++ {
		probs, err := c.ListPage(ctx, page)
		if err != nil {
			if errors.Is(err, ErrBlocked) {
				return nil, err
			}
			break
		}
		if len(probs) == 0 {
			break
		}
		for _, p := range probs {
			if matchAll(p.Title, words) {
				out = append(out, p)
				if limit > 0 && len(out) >= limit {
					return out, nil
				}
			}
		}
	}
	return out, nil
}

func matchAll(title string, words []string) bool {
	t := strings.ToLower(title)
	for _, w := range words {
		if !strings.Contains(t, w) {
			return false
		}
	}
	return true
}

// get fetches url and returns the response body with pacing and retries.
func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", rawURL, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound {
		return nil, false, ErrNotFound
	}
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}

	if isBlocked(b) {
		return nil, false, ErrBlocked
	}
	return b, false, nil
}

func isBlocked(body []byte) bool {
	s := string(body)
	return strings.Contains(s, "Security Verification") ||
		strings.Contains(s, "grecaptcha") ||
		strings.Contains(s, "stackprotect")
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// --- HTML parsers ---

var (
	tagRE        = regexp.MustCompile(`(?is)<[^>]+>`)
	brRE         = regexp.MustCompile(`(?i)<br\s*/?>`)
	pRE          = regexp.MustCompile(`(?i)</?p[^>]*>`)
	h2RE         = regexp.MustCompile(`(?i)<h2[^>]*>(.*?)</h2>`)
	diffImgRE    = regexp.MustCompile(`(?i)<img[^>]+title="(\d+)%"`)
	solvedRE     = regexp.MustCompile(`(?i)([\d,]+)\s*(?:people|members|users)?\s*have\s*solved`)
	numCommasRE  = regexp.MustCompile(`[\d,]+`)
	problemBodyRE = regexp.MustCompile(`(?is)<div[^>]+class="[^"]*problem_content[^"]*"[^>]*>(.*?)</div>`)
	trRE         = regexp.MustCompile(`(?is)<tr[^>]*>(.*?)</tr>`)
	tdRE         = regexp.MustCompile(`(?is)<td[^>]*>(.*?)</td>`)
	aRE          = regexp.MustCompile(`(?is)<a[^>]+>(.*?)</a>`)
)

func parseProblem(body []byte, id int, rawURL string) (*ProblemDetail, error) {
	s := string(body)

	title := ""
	if m := h2RE.FindStringSubmatch(s); len(m) > 1 {
		title = stripHTML(m[1])
	}

	statement := ""
	if m := problemBodyRE.FindStringSubmatch(s); len(m) > 1 {
		statement = htmlToText(m[1])
	}

	difficulty := 0
	if m := diffImgRE.FindStringSubmatch(s); len(m) > 1 {
		difficulty, _ = strconv.Atoi(m[1])
	}

	solved := 0
	if m := solvedRE.FindStringSubmatch(s); len(m) > 1 {
		solved = parseSolvedCount(m[1])
	}

	return &ProblemDetail{
		ID:         id,
		Title:      title,
		URL:        rawURL,
		Difficulty: difficulty,
		Solved:     solved,
		Statement:  statement,
	}, nil
}

func parseRecent(body []byte) ([]Problem, error) {
	return parseTable(body)
}

func parseArchives(body []byte) ([]Problem, error) {
	return parseTable(body)
}

// parseTable extracts Problem records from an HTML table on recent or archives pages.
func parseTable(body []byte) ([]Problem, error) {
	s := string(body)
	var out []Problem
	for _, rowMatch := range trRE.FindAllStringSubmatch(s, -1) {
		if len(rowMatch) < 2 {
			continue
		}
		row := rowMatch[1]
		cells := tdRE.FindAllStringSubmatch(row, -1)
		if len(cells) < 2 {
			continue
		}

		idText := stripHTML(cells[0][1])
		id, err := strconv.Atoi(strings.TrimSpace(idText))
		if err != nil || id <= 0 {
			continue
		}

		titleCell := cells[1][1]
		title := ""
		if m := aRE.FindStringSubmatch(titleCell); len(m) > 1 {
			title = stripHTML(m[1])
		} else {
			title = stripHTML(titleCell)
		}
		title = strings.TrimSpace(title)
		if title == "" {
			continue
		}

		solved := 0
		if len(cells) >= 3 {
			solved = parseSolvedCount(cells[2][1])
		}

		difficulty := 0
		if len(cells) >= 4 {
			if m := diffImgRE.FindStringSubmatch(cells[3][1]); len(m) > 1 {
				difficulty, _ = strconv.Atoi(m[1])
			}
		}

		out = append(out, Problem{
			ID:         id,
			Title:      title,
			URL:        fmt.Sprintf("%s/problem=%d", BaseURL, id),
			Difficulty: difficulty,
			Solved:     solved,
		})
	}
	return out, nil
}

func stripHTML(s string) string {
	s = tagRE.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func htmlToText(s string) string {
	s = brRE.ReplaceAllString(s, "\n")
	s = pRE.ReplaceAllString(s, "\n")
	s = tagRE.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	s = strings.ReplaceAll(s, "&quot;", `"`)
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&nbsp;", " ")

	lines := strings.Split(s, "\n")
	var out []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n\n")
}

func parseSolvedCount(s string) int {
	s = strings.ReplaceAll(s, ",", "")
	m := numCommasRE.FindString(stripHTML(s))
	if m == "" {
		return 0
	}
	n, _ := strconv.Atoi(m)
	return n
}
