package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type config struct {
	timeout time.Duration
}

type result struct {
	URL      string   `json:"url"`
	Score    int      `json:"score"`
	MaxScore int      `json:"max_score"`
	Missing  []string `json:"missing,omitempty"`
	Error    string   `json:"error,omitempty"`
}

type rule struct {
	name  string
	valid func(string) bool
}

var rules = []rule{
	{"strict-transport-security", func(v string) bool {
		return strings.Contains(strings.ToLower(v), "max-age=")
	}},
	{"content-security-policy", func(v string) bool {
		return strings.Contains(v, "default-src") || strings.Contains(v, "script-src")
	}},
	{"x-content-type-options", func(v string) bool {
		return strings.EqualFold(strings.TrimSpace(v), "nosniff")
	}},
	{"x-frame-options", func(v string) bool {
		v = strings.ToUpper(strings.TrimSpace(v))
		return v == "DENY" || v == "SAMEORIGIN"
	}},
	{"referrer-policy", func(v string) bool {
		return strings.TrimSpace(v) != ""
	}},
	{"permissions-policy", func(v string) bool {
		return strings.TrimSpace(v) != ""
	}},
}

func readURLs(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var urls []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if _, err := url.ParseRequestURI(line); err != nil {
			return nil, fmt.Errorf("invalid url %q: %w", line, err)
		}
		urls = append(urls, line)
	}
	return urls, nil
}

func auditURLs(ctx context.Context, urls []string, cfg config) []result {
	client := &http.Client{Timeout: cfg.timeout}
	out := make([]result, 0, len(urls))
	for _, raw := range urls {
		out = append(out, auditOne(ctx, client, raw))
	}
	return out
}

func auditOne(ctx context.Context, client *http.Client, raw string) result {
	res := result{URL: raw, MaxScore: len(rules)}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("User-Agent", "hadit/0.1")
	resp, err := client.Do(req)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		res.Error = fmt.Sprintf("status %d", resp.StatusCode)
		return res
	}
	for _, r := range rules {
		value := resp.Header.Get(r.name)
		if value == "" || !r.valid(value) {
			res.Missing = append(res.Missing, r.name)
			continue
		}
		res.Score++
	}
	return res
}
