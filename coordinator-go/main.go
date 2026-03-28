package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Worker struct {
	ID           string    `json:"id"`
	Capabilities string    `json:"capabilities"`
	LastSeen     time.Time `json:"lastSeen"`
	Status       string    `json:"status"`
}

type Session struct {
	ID                string    `json:"id"`
	Coin              string    `json:"coin"`
	Wallet            string    `json:"wallet"`
	WorkersRequired   int       `json:"workersRequired"`
	PricePerWorkerUsd float64   `json:"pricePerWorkerUsd"`
	DurationHours     int       `json:"durationHours"`
	CreatedAt         time.Time `json:"createdAt"`
}

type Store struct {
	mu       sync.RWMutex
	workers  map[string]Worker
	sessions map[string]Session
}

func newStore() *Store {
	return &Store{workers: make(map[string]Worker), sessions: make(map[string]Session)}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	store := newStore()
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/v1/workers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		store.mu.RLock()
		defer store.mu.RUnlock()
		workers := make([]Worker, 0, len(store.workers))
		for _, wk := range store.workers {
			workers = append(workers, wk)
		}
		writeJSON(w, http.StatusOK, workers)
	})

	mux.HandleFunc("/v1/workers/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			ID           string `json:"id"`
			Capabilities string `json:"capabilities"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.ID == "" {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}
		worker := Worker{ID: payload.ID, Capabilities: payload.Capabilities, LastSeen: time.Now().UTC(), Status: "online"}
		store.mu.Lock()
		store.workers[payload.ID] = worker
		store.mu.Unlock()
		writeJSON(w, http.StatusCreated, worker)
	})

	mux.HandleFunc("/v1/workers/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || payload.ID == "" {
			http.Error(w, "invalid payload", http.StatusBadRequest)
			return
		}

		store.mu.Lock()
		worker, ok := store.workers[payload.ID]
		if !ok {
			store.mu.Unlock()
			http.Error(w, "worker not found", http.StatusNotFound)
			return
		}
		worker.LastSeen = time.Now().UTC()
		worker.Status = "online"
		store.workers[payload.ID] = worker
		store.mu.Unlock()

		writeJSON(w, http.StatusOK, worker)
	})

	mux.HandleFunc("/v1/sessions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			store.mu.RLock()
			sessions := make([]Session, 0, len(store.sessions))
			for _, s := range store.sessions {
				sessions = append(sessions, s)
			}
			store.mu.RUnlock()
			writeJSON(w, http.StatusOK, sessions)
		case http.MethodPost:
			var in Session
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				http.Error(w, "invalid payload", http.StatusBadRequest)
				return
			}
			if in.ID == "" {
				in.ID = "sess-" + time.Now().UTC().Format("20060102150405")
			}
			in.CreatedAt = time.Now().UTC()
			store.mu.Lock()
			store.sessions[in.ID] = in
			store.mu.Unlock()
			writeJSON(w, http.StatusCreated, in)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Printf("coordinator listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
