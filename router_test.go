package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Static files are served from /public/ only; every other unknown path gets the styled
// 404 page in a browser and plain text otherwise (htmx, the game). Neither touches the
// database, so this runs without SOLN_TEST_DB_ROOT_DSN.
func TestRouterStaticAndNotFound(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	get := func(path, accept string) (int, string, string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodGet, srv.URL+path, nil)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header.Get("Content-Type"), string(body)
	}

	if code, _, _ := get("/public/styles.css", ""); code != http.StatusOK {
		t.Errorf("/public/styles.css: got %d, want 200", code)
	}
	code, ctype, body := get("/no-such-page", "text/html,application/xhtml+xml")
	if code != http.StatusNotFound || !strings.HasPrefix(ctype, "text/html") || !strings.Contains(body, "This page doesn") {
		t.Errorf("unknown page in a browser: got %d %q, want the styled 404 page", code, ctype)
	}
	code, ctype, _ = get("/no-such-page", "")
	if code != http.StatusNotFound || !strings.HasPrefix(ctype, "text/plain") {
		t.Errorf("unknown page without Accept: text/html: got %d %q, want a plain-text 404", code, ctype)
	}
}
