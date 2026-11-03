package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeAssetsAllowlist(t *testing.T) {
	root := t.TempDir()

	for name, content := range map[string]string{
		"index.html":    "<html>playground</html>",
		"playground.js": "console.log('playground')",
		"wasm_exec.js":  "",
		"basa.wasm":     "",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	handler := secure(serveAssets(root, playgroundAssets))

	for _, path := range []string{"/", "/index.html", "/playground.js", "/wasm_exec.js", "/basa.wasm"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))

		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d", path, recorder.Code)
		}

		if recorder.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("%s is missing the CSP header", path)
		}
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/secret.txt", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("unlisted file returned %d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/../../etc/passwd", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("path traversal returned %d", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", nil))

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST returned %d", recorder.Code)
	}
}

func TestServeAssetsRejectsNonRegularFile(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "index.html")

	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}

	handler := serveAssets(root, map[string]string{"/": "index.html"})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("directory asset returned %d", recorder.Code)
	}
}

func TestRestrictHost(t *testing.T) {
	handler := restrictHost("127.0.0.1:8080", http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("ok"))
	}))

	for _, host := range []string{"127.0.0.1:8080", "localhost:8080", "LOCALHOST:8080", "localhost.:8080", "[::1]:8080", "[::1]"} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Host = host
		handler.ServeHTTP(recorder, request)

		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d", host, recorder.Code)
		}
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Host = "evil.example"
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("foreign host returned %d", recorder.Code)
	}
}

func TestSecureHeaders(t *testing.T) {
	handler := secure(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		_, _ = writer.Write([]byte("ok"))
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	for header, expected := range map[string]string{
		"Cache-Control":          "no-store",
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	} {
		if actual := recorder.Header().Get(header); actual != expected {
			t.Fatalf("%s = %q, want %q", header, actual, expected)
		}
	}

	csp := recorder.Header().Get("Content-Security-Policy")

	if !strings.Contains(csp, "wasm-unsafe-eval") ||
		!strings.Contains(csp, "frame-ancestors 'none'") ||
		!strings.Contains(csp, "object-src 'none'") {
		t.Fatalf("CSP is incomplete: %q", csp)
	}

	if actual := recorder.Header().Get("Cross-Origin-Resource-Policy"); actual != "same-origin" {
		t.Fatalf("Cross-Origin-Resource-Policy = %q", actual)
	}

	if actual := recorder.Header().Get("Cross-Origin-Opener-Policy"); actual != "same-origin" {
		t.Fatalf("Cross-Origin-Opener-Policy = %q", actual)
	}
}
