package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	if err := serveSite(os.Getenv("WEBSITE_URL")); err != nil {
		log.Fatal(err)
	}
}

func serveSite(websiteURL string) error {
	fetcher := &http.Client{Timeout: 20 * time.Second}
	response, err := fetcher.Get(websiteURL)
	if err != nil {
		return fmt.Errorf("fetch website: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch website: HTTP %d", response.StatusCode)
	}

	const maxPageSize = 5 << 20
	page, err := io.ReadAll(io.LimitReader(response.Body, maxPageSize+1))
	if err != nil {
		return fmt.Errorf("read website: %w", err)
	}
	if len(page) > maxPageSize {
		return fmt.Errorf("website exceeds the 5 MiB limit")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
		_, _ = w.Write(page)
	})
	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	return server.ListenAndServe()
}
