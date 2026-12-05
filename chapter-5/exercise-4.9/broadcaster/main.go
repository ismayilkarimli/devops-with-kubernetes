package main

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/nats-io/nats.go"
)

var env, webhookURL string

func main() {
	env = os.Getenv("APP_ENV")
	webhookURL = os.Getenv("WEBHOOK_URL")
	natsURL := os.Getenv("NATS_URL")
	if env == "" || natsURL == "" || webhookURL == "" {
		log.Fatal("APP_ENV, NATS_URL, and WEBHOOK_URL are required")
	}

	conn, err := nats.Connect(natsURL, nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	for _, subject := range []string{"todo_save", "todo_update"} {
		_, err := conn.QueueSubscribe(subject, "broadcasters", handleMsg)
		if err != nil {
			log.Fatal(err)
		}
	}
	log.Print("subscribed to todo_save and todo_update in queue group broadcasters")
	select {}
}

func handleMsg(msg *nats.Msg) {
	if env == "STAGE" {
		log.Printf("message: %s, %s", msg.Subject, msg.Data)
		return
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp, err := client.Post(webhookURL, "application/json", bytes.NewReader(msg.Data))
	if err != nil {
		log.Printf("forward %s: %v", msg.Subject, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("forward %s: HTTP %d", msg.Subject, resp.StatusCode)
		return
	}
	log.Printf("forwarded %s: HTTP %d %s", msg.Subject, resp.StatusCode, msg.Data)
}
