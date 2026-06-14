// Package mathnet is the library behind the mathnet command line:
// the HTTP client, request shaping, and the typed data models for the
// MathNet olympiad math dataset on HuggingFace.
//
// The Client here is the spine every command shares. It sets a real
// User-Agent, paces requests so a busy session stays polite, and retries the
// transient failures (429 and 5xx) that any public API throws under load.
package mathnet

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const DefaultUserAgent = "mathnet-cli/dev (+https://github.com/tamnd/mathnet-cli)"

const datasetURL = "https://huggingface.co/datasets/ShadenA/MathNet"

// Config holds constructor parameters.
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
		BaseURL:   "https://datasets-server.huggingface.co",
		UserAgent: DefaultUserAgent,
		Rate:      500 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to the HuggingFace datasets-server API for MathNet problems.
type Client struct {
	cfg        Config
	httpClient *http.Client
	mu         sync.Mutex
	last       time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:        cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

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
		b, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return b, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get: %w", lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.httpClient.Do(req)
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

	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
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

// List fetches a page of olympiad math problems from MathNet.
// offset is the row index to start from, limit is the number of rows to fetch.
// Returns the problems, the total row count in the dataset, and any error.
func (c *Client) List(ctx context.Context, offset, limit int) ([]Problem, int, error) {
	if limit <= 0 {
		limit = 50
	}
	url := fmt.Sprintf("%s/rows?dataset=ShadenA%%2FMathNet&config=all&split=train&offset=%d&length=%d",
		c.cfg.BaseURL, offset, limit)
	raw, err := c.get(ctx, url)
	if err != nil {
		return nil, 0, err
	}

	var resp rowsResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, 0, fmt.Errorf("decode response: %w", err)
	}

	out := make([]Problem, 0, len(resp.Rows))
	for _, r := range resp.Rows {
		out = append(out, Problem{
			Rank:        r.RowIdx + 1,
			ID:          r.Row.ID,
			Country:     r.Row.Country,
			Competition: r.Row.Competition,
			Problem:     truncate(r.Row.Problem, 120),
			Language:    r.Row.Language,
			Type:        r.Row.Type,
			Answer:      r.Row.Answer,
			URL:         datasetURL,
		})
	}
	return out, resp.NumRowsTotal, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
