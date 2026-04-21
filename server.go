package main

import (
    "encoding/json"
    "github.com/google/uuid"
    "net/http"
    "time"
)

type CreateTransactionRequest struct {
    Amount     float64 `json:"amount"`
    Currency   string  `json:"currency"`
    SenderID   string  `json:"sender_id"`
    ReceiverID string  `json:"receiver_id"`
}

type CreateTransactionResponse struct {
    ID        string    `json:"id"`
    Status    string    `json:"status"`
    Timestamp time.Time `json:"timestamp"`
}

func NewServer(store *TransactionStore) http.Handler {
    mux := http.NewServeMux()
    mux.Handle("/transactions", AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        var req CreateTransactionRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "Invalid request body", http.StatusBadRequest)
            return
        }

        if req.Amount <= 0 {
            http.Error(w, "Amount must be greater than zero", http.StatusBadRequest)
            return
        }

        if !SupportedCurrencies[req.Currency] {
            http.Error(w, "Unsupported currency", http.StatusBadRequest)
            return
        }

        tx := Transaction{
            ID:         uuid.New().String(),
            Amount:     req.Amount,
            Currency:   req.Currency,
            SenderID:   req.SenderID,
            ReceiverID: req.ReceiverID,
            Status:     "SUCCESS",
            CreatedAt:  time.Now(),
        }

        store.Save(tx)

        resp := CreateTransactionResponse{
            ID:        tx.ID,
            Status:    tx.Status,
            Timestamp: tx.CreatedAt,
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(resp)
    })))

    return mux
}