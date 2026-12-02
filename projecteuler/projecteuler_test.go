package projecteuler_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tamnd/projecteuler-cli/projecteuler"
)

func newTestClient(t *testing.T, srv *httptest.Server) *projecteuler.Client {
	t.Helper()
	cfg := projecteuler.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Timeout = 5 * time.Second
	return projecteuler.NewClient(cfg)
}

const sampleProblemHTML = `<!DOCTYPE html>
<html>
<head><title>Problem 1 - Project Euler</title></head>
<body>
<h2>Multiples of 3 or 5</h2>
<div class="problem_content">
<p>If we list all the natural numbers below 10 that are multiples of 3 or 5,
we get 3, 5, 6 and 9. The sum of these multiples is 23.</p>
<p>Find the sum of all the multiples of 3 or 5 below 1000.</p>
</div>
<p>1,234,567 people have solved this problem.</p>
<img title="5%" alt="5% difficulty" />
</body>
</html>`

func TestGetProblem_ok(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/problem=1" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(sampleProblemHTML))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	detail, err := c.GetProblem(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.ID != 1 {
		t.Errorf("ID = %d, want 1", detail.ID)
	}
	if detail.Title != "Multiples of 3 or 5" {
		t.Errorf("Title = %q", detail.Title)
	}
	if detail.Statement == "" {
		t.Error("Statement is empty")
	}
	if detail.Difficulty != 5 {
		t.Errorf("Difficulty = %d, want 5", detail.Difficulty)
	}
	if detail.Solved != 1234567 {
		t.Errorf("Solved = %d, want 1234567", detail.Solved)
	}
}

func TestGetProblem_notFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.GetProblem(context.Background(), 99999)
	if err == nil {
		t.Fatal("expected error for 404, got nil")
	}
}

func TestGetProblem_blocked(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>Security Verification</title></head>
<body><script>grecaptcha.execute('xxx')</script></body></html>`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	_, err := c.GetProblem(context.Background(), 1)
	if err == nil {
		t.Fatal("expected ErrBlocked, got nil")
	}
}

const sampleRecentHTML = `<!DOCTYPE html>
<html>
<body>
<table>
<tr><th>ID</th><th>Title</th><th>Solved</th><th>Diff</th></tr>
<tr>
  <td>902</td>
  <td><a href="problem=902">Lattice Rectangles</a></td>
  <td>12,345</td>
  <td><img title="25%" /></td>
</tr>
<tr>
  <td>901</td>
  <td><a href="problem=901">Number Spirals</a></td>
  <td>8,765</td>
  <td><img title="50%" /></td>
</tr>
</table>
</body>
</html>`

func TestListRecent_ok(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/recent" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(sampleRecentHTML))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	probs, err := c.ListRecent(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(probs) != 2 {
		t.Fatalf("got %d problems, want 2", len(probs))
	}
	if probs[0].ID != 902 {
		t.Errorf("probs[0].ID = %d, want 902", probs[0].ID)
	}
	if probs[0].Title != "Lattice Rectangles" {
		t.Errorf("probs[0].Title = %q", probs[0].Title)
	}
	if probs[0].Solved != 12345 {
		t.Errorf("probs[0].Solved = %d, want 12345", probs[0].Solved)
	}
	if probs[0].Difficulty != 25 {
		t.Errorf("probs[0].Difficulty = %d, want 25", probs[0].Difficulty)
	}
}

func TestListPage_ok(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleRecentHTML))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	probs, err := c.ListPage(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(probs) != 2 {
		t.Fatalf("got %d problems, want 2", len(probs))
	}
}

func TestListPage_empty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><table></table></body></html>`))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	probs, err := c.ListPage(context.Background(), 99)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(probs) != 0 {
		t.Errorf("got %d problems, want 0", len(probs))
	}
}

func TestSearch_matchTitle(t *testing.T) {
	// Server returns 2 problems on page 1, empty on page 2
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			_, _ = w.Write([]byte(sampleRecentHTML))
		} else {
			_, _ = w.Write([]byte(`<html><body><table></table></body></html>`))
		}
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	probs, err := c.Search(context.Background(), "lattice", 10, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(probs) != 1 {
		t.Fatalf("got %d problems, want 1", len(probs))
	}
	if probs[0].Title != "Lattice Rectangles" {
		t.Errorf("Title = %q, want Lattice Rectangles", probs[0].Title)
	}
}

func TestSearch_noMatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleRecentHTML))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	probs, err := c.Search(context.Background(), "zzznonexistent", 10, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(probs) != 0 {
		t.Errorf("got %d results, want 0", len(probs))
	}
}

func TestGetProblem_URL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sampleProblemHTML))
	}))
	defer srv.Close()

	c := newTestClient(t, srv)
	detail, err := c.GetProblem(context.Background(), 42)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantURL := fmt.Sprintf("%s/problem=%d", srv.URL, 42)
	if detail.URL != wantURL {
		t.Errorf("URL = %q, want %q", detail.URL, wantURL)
	}
}
