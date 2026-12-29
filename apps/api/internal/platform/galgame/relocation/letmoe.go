package relocation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// BatchSize is LetMoe's own limit; a larger batch is refused whole.
const BatchSize = 100

type Receipt struct {
	ForumID    int    `json:"forum_id"`
	ResourceID int64  `json:"resource_id"`
	Result     string `json:"result" db:"-"`
	Public     bool   `json:"public"`
	Error      string `json:"error" db:"-"`
}

func (r Receipt) Landed() bool {
	return (r.Result == "created" || r.Result == "exists") && r.ResourceID > 0
}

type LetMoe struct {
	url  string
	key  string
	http *http.Client
}

func NewLetMoe(url, key string) *LetMoe {
	return &LetMoe{url: url, key: key, http: &http.Client{Timeout: 3 * time.Minute}}
}

func (c *LetMoe) Import(ctx context.Context, items []json.RawMessage, dryRun bool) ([]Receipt, error) {
	body, err := json.Marshal(struct {
		DryRun bool              `json:"dry_run"`
		Items  []json.RawMessage `json:"items"`
	}{dryRun, items})
	if err != nil {
		return nil, err
	}
	var data struct {
		Results []Receipt `json:"results"`
	}
	if err := c.do(ctx, http.MethodPost, bytes.NewReader(body), &data); err != nil {
		return nil, err
	}
	if len(data.Results) != len(items) {
		return nil, fmt.Errorf("letmoe import: %d receipts for %d items", len(data.Results), len(items))
	}
	return data.Results, nil
}

// Receipts is LetMoe's own record of everything it imported from the forum.
func (c *LetMoe) Receipts(ctx context.Context) ([]Receipt, error) {
	var data struct {
		Items []Receipt `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, nil, &data); err != nil {
		return nil, err
	}
	return data.Items, nil
}

func (c *LetMoe) do(ctx context.Context, method string, body io.Reader, data any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.url, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	var env struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if resp.StatusCode != http.StatusOK {
		_ = json.Unmarshal(raw, &env)
		return fmt.Errorf("letmoe import: HTTP %d, code %d: %s", resp.StatusCode, env.Code, env.Message)
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("letmoe import: unreadable answer: %w", err)
	}
	if env.Code != 0 {
		return fmt.Errorf("letmoe import: code %d: %s", env.Code, env.Message)
	}
	if err := json.Unmarshal(env.Data, data); err != nil {
		return fmt.Errorf("letmoe import: unreadable data: %w", err)
	}
	return nil
}
