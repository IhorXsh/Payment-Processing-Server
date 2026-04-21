package main

import (
    "errors"
    "sync"
)

type TransactionStore struct {
    mu           sync.RWMutex
    transactions map[string]Transaction
}

func NewTransactionStore() *TransactionStore {
    return &TransactionStore{
        transactions: make(map[string]Transaction),
    }
}

func (s *TransactionStore) Save(tx Transaction) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.transactions[tx.ID] = tx
}

func (s *TransactionStore) Get(id string) (Transaction, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    tx, exists := s.transactions[id]
    if !exists {
        return Transaction{}, errors.New("transaction not found")
    }
    return tx, nil
}