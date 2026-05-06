package main

import (
	"testing"
)

func TestRewriteBody_injectsBaseTag(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)
	input := []byte(`<html><head><title>Login</title></head><body></body></html>`)
	out := rw.RewriteBody(input, "router.local")

	if !contains(out, `<base href="/proxy/">`) {
		t.Errorf("expected base tag, got:\n%s", out)
	}
}

func TestRewriteBody_removesOldBase(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)
	input := []byte(`<html><head><base href="/"><title>X</title></head><body></body></html>`)
	out := rw.RewriteBody(input, "router.local")

	if count := countOccurrences(out, "<base"); count != 1 {
		t.Errorf("expected exactly 1 base tag, got %d", count)
	}
}

func TestRewriteBody_rewritesAbsoluteURLs(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)
	input := []byte(`<link rel="stylesheet" href="https://portal.edu.cn/css/style.css">
<img src="https://portal.edu.cn/img/logo.png">
<form action="https://portal.edu.cn/login">`)
	out := rw.RewriteBody(input, "router.local")

	if !contains(out, `href="/proxy/css/style.css"`) {
		t.Errorf("expected rewritten href, got:\n%s", out)
	}
	if !contains(out, `src="/proxy/img/logo.png"`) {
		t.Errorf("expected rewritten img src, got:\n%s", out)
	}
	if !contains(out, `action="/proxy/login"`) {
		t.Errorf("expected rewritten form action, got:\n%s", out)
	}
}

func TestRewriteBody_ignoresExternalURLs(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)
	input := []byte(`<img src="https://cdn.google.com/image.png">
<script src="https://other-site.com/lib.js">`)
	out := rw.RewriteBody(input, "router.local")

	if !contains(out, `src="https://cdn.google.com/image.png"`) {
		t.Errorf("external URL should not be rewritten")
	}
	if !contains(out, `src="https://other-site.com/lib.js"`) {
		t.Errorf("external URL should not be rewritten")
	}
}

func TestRewriteBody_cssUrls(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)
	input := []byte(`background: url(https://portal.edu.cn/bg.jpg);
background: url("https://portal.edu.cn/bg2.jpg");`)
	out := rw.RewriteBody(input, "router.local")

	if !contains(out, `url(/proxy/bg.jpg)`) {
		t.Errorf("expected rewritten CSS url, got:\n%s", out)
	}
	if !contains(out, `url(/proxy/bg2.jpg)`) {
		t.Errorf("expected rewritten CSS url, got:\n%s", out)
	}
}

func TestRewriteLocation(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)

	tests := []struct {
		input    string
		expected string
	}{
		{"https://portal.edu.cn/success", "/proxy/success"},
		{"https://portal.edu.cn/login?r=/", "/proxy/login?r=/"},
		{"/some/path", "/proxy/some/path"},
		{"http://other.com/page", "http://other.com/page"},
	}
	for _, tt := range tests {
		got := rw.RewriteLocation(tt.input)
		if got != tt.expected {
			t.Errorf("RewriteLocation(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestRewriteBody_protocolRelativeURL(t *testing.T) {
	rw := NewRewriter("https://portal.edu.cn", "", "/proxy", "", 8080)
	input := []byte(`<script src="//portal.edu.cn/js/app.js"></script>`)
	out := rw.RewriteBody(input, "router.local")

	if !contains(out, `src="/proxy/js/app.js"`) {
		t.Errorf("expected rewritten protocol-relative URL, got:\n%s", out)
	}
}

func contains(b []byte, s string) bool {
	return string(b) != "" && containsStr(string(b), s)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func countOccurrences(b []byte, s string) int {
	n := 0
	start := 0
	for {
		idx := indexAt(string(b), s, start)
		if idx < 0 {
			break
		}
		n++
		start = idx + len(s)
	}
	return n
}

func indexAt(s, substr string, start int) int {
	if start < 0 || start >= len(s) {
		return -1
	}
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
