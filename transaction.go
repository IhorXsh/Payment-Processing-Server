package main

import "time"

type Transaction struct {
    ID         string    `json:"id"`
    Amount     float64   `json:"amount"`
    Currency   string    `json:"currency"`
    SenderID   string    `json:"sender_id"`
    ReceiverID string    `json:"receiver_id"`
    Status     string    `json:"status"`
    CreatedAt  time.Time `json:"created_at"`
}

var SupportedCurrencies = map[string]bool{
    "USD": true,
    "EUR": true,
    "GBP": true,
}