package main

import (
	"flag"
	"fmt"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var playgroundAssets = map[string]string{
	"/":              "index.html",
	"/index.html":    "index.html",
	"/playground.js": "playground.js",
	"/wasm_exec.js":  "wasm_exec.js",
	"/basa.wasm":     "basa.wasm",
}

func main() {
	address := flag.String("addr", "127.0.0.1:8080", "listen address")
	directory := flag.String("dir", "playground", "playground asset directory")
	flag.Parse()

	root, err := filepath.Abs(*directory)
	if err != nil {
		log.Fatalf("resolve playground directory: %v", err)
	}

	for _, name := range []string{"index.html", "playground.js", "wasm_exec.js", "basa.wasm"} {
		path := filepath.Join(root, name)

		if !regularFile(path) {
			log.Fatalf("missing or non-regular %s in %s\nBuild it with: python scripts/build_playground.py", name, root)
		}
	}

	if err := mime.AddExtensionType(".wasm", "application/wasm"); err != nil {
		log.Fatalf("set wasm media type: %v", err)
	}

	server := &http.Server{
		Addr:              *address,
		Handler:           restrictHost(*address, secure(serveAssets(root, playgroundAssets))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	fmt.Printf("Basa playground: http://%s\n", *address)
	fmt.Println("Press Ctrl+C to stop.")

	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func serveAssets(root string, assets map[string]string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			writer.Header().Set("Allow", "GET, HEAD")
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		name, ok := assets[request.URL.Path]
		if !ok {
			http.NotFound(writer, request)
			return
		}

		path := filepath.Join(root, name)
		if !regularFile(path) {
			http.NotFound(writer, request)
			return
		}

		file, err := os.Open(path)
		if err != nil {
			http.NotFound(writer, request)
			return
		}

		defer func() {
			_ = file.Close()
		}()

		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(writer, request)
			return
		}

		http.ServeContent(writer, request, name, info.ModTime(), file)
	})
}

func regularFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular()
}

func restrictHost(address string, next http.Handler) http.Handler {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return next
	}

	if !loopbackHost(host) {
		return next
	}

	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestHost, _, err := net.SplitHostPort(request.Host)
		if err != nil {
			requestHost = request.Host
		}

		if !loopbackHost(requestHost) {
			http.Error(writer, "host not allowed", http.StatusForbidden)
			return
		}

		next.ServeHTTP(writer, request)
	})
}

func loopbackHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))

	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}

	if index := strings.IndexByte(host, '%'); index >= 0 {
		host = host[:index]
	}

	if host == "localhost" {
		return true
	}

	parsed := net.ParseIP(host)
	return parsed != nil && parsed.IsLoopback()
}

func secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Cache-Control", "no-store")
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("X-Frame-Options", "DENY")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		writer.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		writer.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		writer.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		writer.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		next.ServeHTTP(writer, request)
	})
}
