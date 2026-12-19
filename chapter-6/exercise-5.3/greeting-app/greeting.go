package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	version := os.Getenv("VERSION")
	if version == "" {
		version = "1"
	}
	addr := ":" + port

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		fmt.Fprint(w, "ok")
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("received request")
		w.WriteHeader(200)
		html := fmt.Sprintf("Hello from version %s", version)
		fmt.Fprint(w, html)
	})

	fmt.Println("Greeting app started in port", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
