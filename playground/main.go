package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultAddr       = "127.0.0.1:8080"
	playgroundCompile = "https://play.golang.org/compile"
	maxCodeSize       = 1 << 20 // 1 MiB
)

var playgroundClient = &http.Client{Timeout: 65 * time.Second}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = defaultAddr
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/compile", handleCompile)
	mux.HandleFunc("/", serveLesson)

	server := &http.Server{
		Addr:              addr,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Go Deep Dive lesson: http://%s", addr)
	log.Printf("Compile endpoint: http://%s/compile", addr)
	log.Fatal(server.ListenAndServe())
}

func serveLesson(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	lessonPath := filepath.Join("..", "docs", "lessons", "phase-01", "Go-Lesson-01-Memory-Model.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.ServeFile(w, r, lessonPath)
}

func handleCompile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Only accept same-origin browser requests. The server binds to loopback by default.
	if origin := r.Header.Get("Origin"); origin != "" {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host != r.Host || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			http.Error(w, "cross-origin request denied", http.StatusForbidden)
			return
		}
	}
	if r.ContentLength > maxCodeSize {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return
	}

	body := http.MaxBytesReader(w, r.Body, maxCodeSize)
	defer body.Close()

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	upstreamRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, playgroundCompile, body)
	if err != nil {
		http.Error(w, "could not prepare Playground request", http.StatusInternalServerError)
		return
	}
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/x-www-form-urlencoded"
	}
	upstreamRequest.Header.Set("Content-Type", contentType)

	upstreamResponse, err := playgroundClient.Do(upstreamRequest)
	if err != nil {
		log.Printf("Playground request failed: %v", err)
		http.Error(w, "Go Playground is temporarily unavailable", http.StatusBadGateway)
		return
	}
	defer upstreamResponse.Body.Close()

	responseType := upstreamResponse.Header.Get("Content-Type")
	if responseType == "" {
		responseType = "application/json; charset=utf-8"
	}
	w.Header().Set("Content-Type", responseType)
	w.WriteHeader(upstreamResponse.StatusCode)
	if _, err := io.Copy(w, upstreamResponse.Body); err != nil {
		log.Printf("Copy Playground response: %v", err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self' https: data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		if strings.HasPrefix(r.URL.Path, "/compile") && r.URL.Path != "/compile" {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
