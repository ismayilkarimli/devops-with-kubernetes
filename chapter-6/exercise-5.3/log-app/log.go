package main

import (
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"time"
)

func fetchPongs() string {
	pongUrl := os.Getenv("PONG_SERVICE_URL")
	if pongUrl == "" {
		pongUrl = "http://ping-app-svc:2346/pings"
	}

	resp, err := http.Get(pongUrl)
	if err != nil {
		return "0"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "0"
	}

	if n := strings.TrimSpace(string(body)); n != "" {
		return n
	}
	return "0"
}

func greetingMessage() string {
	greetingUrl := os.Getenv("GREETING_SERVICE_URL")
	if greetingUrl == "" {
		greetingUrl = "http://greeting-app-svc:2347/"
	}

	resp, err := http.Get(greetingUrl)
	if err != nil {
		return "0"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "0"
	}

	if n := strings.TrimSpace(string(body)); n != "" {
		return n
	}
	return "0"
}

// generateRandomString picks random characters from a given charset
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.IntN(len(charset))]
	}

	return string(result)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("healthy")
		w.WriteHeader(200)
		fmt.Fprint(w, "ok")
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fileContent, err := os.ReadFile("/etc/config/information.txt")
		if err != nil {
			fileContent = []byte("could not read file")
		}
		message := os.Getenv("MESSAGE")
		if message == "" {
			message = "no message"
		}

		timestamp := time.Now().Format(time.RFC3339)
		uuid := generateRandomString(14)

		html := fmt.Sprintf("file content: %s\nenv variable: MESSAGE=%s\n%s : %s.\nPing / Pongs: %s\ngreetings: %s",
			strings.TrimSpace(string(fileContent)), message, timestamp, uuid, fetchPongs(), greetingMessage())
		fmt.Fprint(w, html)
	})

	fmt.Println("Log app server started in port", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
