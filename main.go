package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/redis/go-redis/v9"
)

func main() {

	port := getEnv("PORT", "8080")

	rdb := redis.NewClient(&redis.Options{
		Addr:     getEnv("REDIS_HOST", "localhost") + ":" + getEnv("REDIS_PORT", "6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
	})

	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		count, err := rdb.Incr(r.Context(), "visits").Result()
		if err != nil {
			log.Println("redis error:", err)
			http.Error(w, "database unavailable", http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(w, "Visits: %d\n", count)
	})

	log.Println("listening on", ":"+port)
	log.Fatal(http.ListenAndServe(":"+port, nil))

}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
