package nand2tetris_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/nand2tetris-cli/nand2tetris"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request missing User-Agent")
		}
		// Serve a minimal response so the ping succeeds.
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
}

func newTestClient(baseURL string) *nand2tetris.Client {
	cfg := nand2tetris.DefaultConfig()
	cfg.BaseURL = baseURL
	cfg.Rate = 0
	cfg.Retries = 0
	cfg.Timeout = 5 * time.Second
	return nand2tetris.NewClient(cfg)
}

func TestProjectsCount(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	projects, err := c.Projects(context.Background(), 0)
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	if len(projects) != 12 {
		t.Fatalf("got %d projects, want 12", len(projects))
	}
}

func TestProjectsLimit(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	projects, err := c.Projects(context.Background(), 6)
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}
	if len(projects) != 6 {
		t.Fatalf("got %d projects with limit 6, want 6", len(projects))
	}
}

func TestProjectsFields(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	projects, err := c.Projects(context.Background(), 0)
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}

	// First project: Boolean Logic (Hardware)
	p0 := projects[0]
	if p0.Number != 1 {
		t.Errorf("project 0 number = %d, want 1", p0.Number)
	}
	if !strings.Contains(p0.Title, "Boolean Logic") {
		t.Errorf("project 0 title = %q, want Boolean Logic", p0.Title)
	}
	if p0.Part != "Hardware" {
		t.Errorf("project 0 part = %q, want Hardware", p0.Part)
	}
	if p0.URL == "" {
		t.Error("project 0 URL is empty")
	}
	if p0.Description == "" {
		t.Error("project 0 description is empty")
	}

	// Last project: Operating System (Software)
	p11 := projects[11]
	if p11.Number != 12 {
		t.Errorf("project 11 number = %d, want 12", p11.Number)
	}
	if !strings.Contains(p11.Title, "Operating System") {
		t.Errorf("project 11 title = %q, want Operating System", p11.Title)
	}
	if p11.Part != "Software" {
		t.Errorf("project 11 part = %q, want Software", p11.Part)
	}
}

func TestProjectsParts(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	projects, err := c.Projects(context.Background(), 0)
	if err != nil {
		t.Fatalf("Projects: %v", err)
	}

	var hardware, software int
	for _, p := range projects {
		switch p.Part {
		case "Hardware":
			hardware++
		case "Software":
			software++
		}
	}
	if hardware != 6 {
		t.Errorf("got %d Hardware projects, want 6", hardware)
	}
	if software != 6 {
		t.Errorf("got %d Software projects, want 6", software)
	}
}

func TestSearchByTitle(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "compiler", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results for 'compiler', want 2", len(results))
	}
}

func TestSearchByPart(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "hardware", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 6 {
		t.Fatalf("got %d results for 'hardware', want 6", len(results))
	}
}

func TestSearchNoMatch(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "zzznomatch", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 0 {
		t.Fatalf("got %d results for no-match query, want 0", len(results))
	}
}

func TestSearchLimit(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	c := newTestClient(srv.URL)
	results, err := c.Search(context.Background(), "software", 2)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results with limit 2, want 2", len(results))
	}
}

func TestRetryOn503(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	cfg := nand2tetris.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	cfg.Timeout = 10 * time.Second
	c := nand2tetris.NewClient(cfg)

	_, err := c.Projects(context.Background(), 0)
	if err != nil {
		t.Fatalf("expected retry to succeed: %v", err)
	}
	if hits < 3 {
		t.Errorf("expected at least 3 hits, got %d", hits)
	}
}

func TestPingFailureReturnsStaticData(t *testing.T) {
	// Server that always returns 500 — ping fails but we still get static data.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	cfg := nand2tetris.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 0
	cfg.Timeout = 5 * time.Second
	c := nand2tetris.NewClient(cfg)

	projects, err := c.Projects(context.Background(), 0)
	// Error is expected (ping failed), but we should still get the 12 projects.
	if err == nil {
		t.Fatal("expected error when ping fails, got nil")
	}
	if len(projects) != 12 {
		t.Fatalf("got %d projects even after ping failure, want 12", len(projects))
	}
}
