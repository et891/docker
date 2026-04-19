package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"
)

type Response struct {
	Message   string            `json:"message"`
	Headers   map[string]string `json:"headers"`
	Timestamp string            `json:"timestamp"`
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		headers := make(map[string]string)
		for k, v := range r.Header {
			headers[k] = v[0]
		}

		resp := Response{
			Message:   "ok",
			Headers:   headers,
			Timestamp: time.Now().Format(time.RFC3339),
		}

		log.Println("REQUEST /", headers)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// endpoint для теста timeout
	http.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		log.Println("SLOW request started")
		time.Sleep(5 * time.Second)

		w.Write([]byte("slow response"))
	})

	// endpoint для ошибки
	http.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})

	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	log.Println("Server started on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}