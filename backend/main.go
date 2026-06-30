package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
)

func main() {
	seedFlag := flag.Bool("seed", false, "seed the database with sample data, then exit")
	dbPath := flag.String("db", "feed.db", "path to the SQLite database file")
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()

	db, err := openDB(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if *seedFlag {
		if err := seed(db); err != nil {
			log.Fatalf("seed: %v", err)
		}
		log.Println("seed complete")
		return
	}

	s := &server{db: db}

	// Go 1.22+ 的 ServeMux 原生支援 method + pattern,不需額外 router。
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", s.handleUsers)
	mux.HandleFunc("POST /posts", s.handleCreatePost)
	mux.HandleFunc("GET /feed", s.handleFeed)

	log.Printf("listening on %s", *addr)
	if err := http.ListenAndServe(*addr, withCORS(mux)); err != nil {
		log.Fatal(err)
	}
}

// withCORS 只允許前端 dev 來源(Vite 預設 5173)。極簡,不裝套件。
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
