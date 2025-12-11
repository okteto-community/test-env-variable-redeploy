package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", helloHandler)

	port := getPort()
	log.Printf("Starting server on %s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	subject := getHelloSubject()
	message := fmt.Sprintf("Hello %s", subject)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(message))
}

func getHelloSubject() string {
	// Use "World" by default
	subject := "World"

	// If HELLO_SUBJECT exists in the environment (even if empty),
	// replace the default.
	if v, ok := os.LookupEnv("HELLO_SUBJECT"); ok {
		subject = v
	}

	return subject
}

func getPort() string {
	// Optional: respect PORT env var, default to :8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return ":" + port
}
