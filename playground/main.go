package main

import (
	"context"
	"io"
	"log"
	"net/http"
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

var (
	playgroundClient = &http.Client{Timeout: 65 * time.Second}
	allowedOrigins   = loadAllowedOrigins()
)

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
	log.Printf("Allowed browser origins: %s", strings.Join(sortedOrigins(allowedOrigins), ", "))
	log.Fatal(server.ListenAndServe())
}

func loadAllowedOrigins() map[string]struct{} {
	// Exact origins only (scheme + host + port). Do not use "*" or "null".
	// Add the ChatGPT Preview origin only after inspecting it in the lesson UI.
	raw := os.Getenv("PLAYGROUND_ALLOWED_ORIGINS")
	if raw == "" {
		raw = "http://localhost:8080,http://127.0.0.1:8080"
	}
	allowed := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(item)
		if origin == "" || origin == "*" || origin == "null" {
			continue
		}
		allowed[origin] = struct{}{}
	}
	return allowed
}

func sortedOrigins(origins map[string]struct{}) []string {
	result := make([]string, 0, len(origins))
	for origin := range origins {
		result = append(result, origin)
	}
	return result
}

func originAllowed(origin string) bool {
	_, ok := allowedOrigins[origin]
	return ok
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
	origin := r.Header.Get("Origin")
	if origin != "" {
		if !originAllowed(origin) {
			http.Error(w, "origin is not in PLAYGROUND_ALLOWED_ORIGINS", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Add("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Max-Age", "600")
	}

	// Support standard CORS preflight. Do not require PNA-specific headers:
	// modern Edge/Chrome use Local Network Access permissions instead.
	if r.Method == http.MethodOptions {
		if origin == "" {
			http.Error(w, "Origin header required for preflight", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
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
	upstreamRequest.Header.Set("User-Agent", "go-deep-dive-learning/1.0 (+https://github.com/vuongthanh148/go-deep-dive)")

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
		if strings.HasPrefix(r.URL.Path, "/compile") && r.URL.Path != "/compile" {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
