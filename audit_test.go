package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadURLsSkipsComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urls.txt")
	body := "# archive targets\n\nhttps://one.test\nhttps://two.test/path\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	urls, err := readURLs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 2 || urls[0] != "https://one.test" {
		t.Fatalf("unexpected urls: %#v", urls)
	}
}

func TestAuditOneFullScore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "geolocation=()")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	got := auditOne(context.Background(), srv.Client(), srv.URL)
	if got.Error != "" {
		t.Fatal(got.Error)
	}
	if got.Score != got.MaxScore {
		t.Fatalf("score = %d/%d", got.Score, got.MaxScore)
	}
}

func TestAuditOneListsMissing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	got := auditOne(context.Background(), srv.Client(), srv.URL)
	if got.Score != 1 {
		t.Fatalf("score = %d", got.Score)
	}
	if len(got.Missing) != len(rules)-1 {
		t.Fatalf("missing = %#v", got.Missing)
	}
}

func TestRunReturnsLowScore(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "urls.txt")
	if err := os.WriteFile(path, []byte(srv.URL+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"--min-score", "4", path}, &out, &errOut)
	if code != 1 {
		t.Fatalf("code = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "low") {
		t.Fatalf("output = %s", out.String())
	}
}

func TestRunRejectsBadScore(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--min-score", "9", "urls.txt"}, &out, &errOut); code != 2 {
		t.Fatalf("code = %d", code)
	}
}
