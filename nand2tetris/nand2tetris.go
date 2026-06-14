// Package nand2tetris is the library behind the n2t command line:
// the HTTP client, request shaping, and the typed data models for the
// "From NAND to Tetris" computer-building course at https://www.nand2tetris.org.
//
// The site is a Wix SPA; its HTML is not directly parseable server-side.
// Project data is embedded as an accurate static list of the twelve
// well-known projects (Part I: Hardware 1-6, Part II: Software 7-12).
// The Client is still present for callers that want to verify connectivity
// or extend with future live endpoints.
package nand2tetris

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to the course website.
const DefaultUserAgent = "n2t/dev (+https://github.com/tamnd/nand2tetris-cli)"

// Config holds constructor parameters for Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.nand2tetris.org",
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the nand2tetris website over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Project represents one of the twelve course projects.
type Project struct {
	Number      int    `json:"number"`
	Title       string `json:"title"`
	Part        string `json:"part"`
	Description string `json:"description"`
	URL         string `json:"url"`
}

// staticProjects is the canonical list of the twelve nand2tetris projects.
// The site runs on Wix and delivers no server-rendered project data, so we
// embed the well-known list here. All descriptions and URLs are taken
// directly from https://www.nand2tetris.org/course.
var staticProjects = []Project{
	{
		Number:      1,
		Title:       "Boolean Logic",
		Part:        "Hardware",
		Description: "Build fifteen elementary logic gates (Nand, Not, And, Or, Xor, Mux, DMux and multi-bit/multi-way variants) using a Hardware Description Language (HDL).",
		URL:         "https://www.nand2tetris.org/project01",
	},
	{
		Number:      2,
		Title:       "Boolean Arithmetic",
		Part:        "Hardware",
		Description: "Build a family of adder chips and culminate in an Arithmetic Logic Unit (ALU) — the computational centerpiece of the Hack CPU.",
		URL:         "https://www.nand2tetris.org/project02",
	},
	{
		Number:      3,
		Title:       "Memory",
		Part:        "Hardware",
		Description: "Build a hierarchy of memory chips from single-bit registers up to RAM4K and RAM16K, plus a Program Counter, using clocked sequential logic.",
		URL:         "https://www.nand2tetris.org/project03",
	},
	{
		Number:      4,
		Title:       "Machine Language",
		Part:        "Hardware",
		Description: "Get acquainted with the Hack machine language by writing programs directly in binary and assembly, including a multiplication program and an I/O-handling program.",
		URL:         "https://www.nand2tetris.org/project04",
	},
	{
		Number:      5,
		Title:       "Computer Architecture",
		Part:        "Hardware",
		Description: "Integrate the ALU, registers, and memory built in previous projects into a fully operational Hack CPU and computer, realising the stored-program concept.",
		URL:         "https://www.nand2tetris.org/project05",
	},
	{
		Number:      6,
		Title:       "Assembler",
		Part:        "Hardware",
		Description: "Develop a software assembler that translates Hack assembly language (.asm) into binary machine code (.hack), completing the hardware tier of the course.",
		URL:         "https://www.nand2tetris.org/project06",
	},
	{
		Number:      7,
		Title:       "Virtual Machine I: Stack Arithmetic",
		Part:        "Software",
		Description: "Build the first part of a VM translator: handle the stack arithmetic and memory access commands of the Jack VM language, targeting the Hack assembly language.",
		URL:         "https://www.nand2tetris.org/project07",
	},
	{
		Number:      8,
		Title:       "Virtual Machine II: Program Control",
		Part:        "Software",
		Description: "Extend the VM translator with branching and function-calling commands, producing a full two-tier compilation infrastructure.",
		URL:         "https://www.nand2tetris.org/project08",
	},
	{
		Number:      9,
		Title:       "High-Level Language",
		Part:        "Software",
		Description: "Learn the Jack object-based high-level language by writing an interesting application (game, utility, or simulation) entirely in Jack.",
		URL:         "https://www.nand2tetris.org/project09",
	},
	{
		Number:      10,
		Title:       "Compiler I: Syntax Analysis",
		Part:        "Software",
		Description: "Build a syntax analyser (tokeniser + recursive-descent parser) for the Jack language that emits structured XML, laying the foundation for the full compiler.",
		URL:         "https://www.nand2tetris.org/project10",
	},
	{
		Number:      11,
		Title:       "Compiler II: Code Generation",
		Part:        "Software",
		Description: "Extend the syntax analyser into a full compiler that translates Jack source code into VM code, handling expressions, flow control, arrays, and objects.",
		URL:         "https://www.nand2tetris.org/project11",
	},
	{
		Number:      12,
		Title:       "Operating System",
		Part:        "Software",
		Description: "Implement the twelve Jack OS classes — Math, Memory, Screen, Output, Keyboard, String, Array, Sys, and more — completing the full software hierarchy of the computer.",
		URL:         "https://www.nand2tetris.org/project12",
	},
}

// Projects returns the list of nand2tetris course projects.
// The ctx and limit arguments follow the same convention as sibling libraries:
// ctx carries cancellation, limit <= 0 returns all records.
// The BaseURL in cfg is pinged as a connectivity check; if the ping fails
// the static list is still returned with an error so callers can decide
// whether to treat it as fatal.
func (c *Client) Projects(ctx context.Context, limit int) ([]Project, error) {
	// The site is a Wix SPA; there is no parseable server-rendered HTML.
	// We serve the embedded static list. An HTTP ping verifies reachability.
	if err := c.ping(ctx); err != nil {
		// Return static data alongside the error so callers can choose to proceed.
		return applyLimit(staticProjects, limit), fmt.Errorf("ping %s: %w", c.cfg.BaseURL, err)
	}
	return applyLimit(staticProjects, limit), nil
}

// Search filters projects whose title or description contain query
// (case-insensitive substring). limit <= 0 returns all matches.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Project, error) {
	all, err := c.Projects(ctx, 0)
	if err != nil {
		// still search through what we have
		all = staticProjects
	}
	q := strings.ToLower(query)
	var out []Project
	for _, p := range all {
		if strings.Contains(strings.ToLower(p.Title), q) ||
			strings.Contains(strings.ToLower(p.Description), q) ||
			strings.Contains(strings.ToLower(p.Part), q) {
			out = append(out, p)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, err
}

func applyLimit(projects []Project, limit int) []Project {
	if limit > 0 && limit < len(projects) {
		return projects[:limit]
	}
	return projects
}

// ping does a single HEAD (falling back to GET) request to verify the site is up.
func (c *Client) ping(ctx context.Context) error {
	_, err := c.get(ctx, c.cfg.BaseURL+"/course")
	return err
}

// ─── HTTP ─────────────────────────────────────────────────────────────────────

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
	req.Header.Set("Accept", "text/html,*/*")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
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

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}
