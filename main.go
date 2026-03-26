package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ─── Models ───────────────────────────────────────────────────────────────────

type Transaction struct {
	ID         string    `json:"id"`
	SenderID   string    `json:"sender_id"`
	ReceiverID string    `json:"receiver_id"`
	Amount     float64   `json:"amount"`
	Currency   string    `json:"currency"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateTransactionRequest struct {
	SenderID   string  `json:"sender_id"`
	ReceiverID string  `json:"receiver_id"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
}

// ─── In-Memory Store ──────────────────────────────────────────────────────────

type Store struct {
	mu           sync.RWMutex
	transactions map[string]Transaction
}

func NewStore() *Store {
	return &Store{transactions: make(map[string]Transaction)}
}

func (s *Store) Save(t Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transactions[t.ID] = t
}

func (s *Store) Get(id string) (Transaction, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.transactions[id]
	return t, ok
}

// ─── Supported Currencies ─────────────────────────────────────────────────────

var supportedCurrencies = map[string]bool{
	"USD": true,
	"EUR": true,
	"GBP": true,
	"UAH": true,
}

// ─── Middleware ───────────────────────────────────────────────────────────────

const apiKey = "secret-api-key-123"

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key != apiKey {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// ─── Handlers ─────────────────────────────────────────────────────────────────

type Handler struct {
	store *Store
}

func (h *Handler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Validation
	if req.Amount <= 0 {
		http.Error(w, `{"error":"amount must be greater than zero"}`, http.StatusBadRequest)
		return
	}
	if !supportedCurrencies[req.Currency] {
		http.Error(w, `{"error":"unsupported currency"}`, http.StatusBadRequest)
		return
	}
	if req.SenderID == "" || req.ReceiverID == "" {
		http.Error(w, `{"error":"sender_id and receiver_id are required"}`, http.StatusBadRequest)
		return
	}

	t := Transaction{
		ID:         uuid.New().String(),
		SenderID:   req.SenderID,
		ReceiverID: req.ReceiverID,
		Amount:     req.Amount,
		Currency:   req.Currency,
		Status:     "completed",
		CreatedAt:  time.Now(),
	}

	h.store.Save(t)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, `{"error":"id is required"}`, http.StatusBadRequest)
		return
	}

	t, ok := h.store.Get(id)
	if !ok {
		http.Error(w, `{"error":"transaction not found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	store := NewStore()
	h := &Handler{store: store}

	http.HandleFunc("/transactions", authMiddleware(h.CreateTransaction))
	http.HandleFunc("/transaction", authMiddleware(h.GetTransaction))

	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
