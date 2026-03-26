package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setup() (*Handler, *httptest.Server) {
	store := NewStore()
	h := &Handler{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("/transactions", authMiddleware(h.CreateTransaction))
	mux.HandleFunc("/transaction", authMiddleware(h.GetTransaction))
	ts := httptest.NewServer(mux)
	return h, ts
}

func TestCreateTransaction_Success(t *testing.T) {
	_, ts := setup()
	defer ts.Close()

	body := `{"sender_id":"user1","receiver_id":"user2","amount":100.50,"currency":"USD"}`
	req, _ := http.NewRequest("POST", ts.URL+"/transactions", bytes.NewBufferString(body))
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}

	var tx Transaction
	json.NewDecoder(resp.Body).Decode(&tx)

	if tx.ID == "" {
		t.Error("expected transaction ID to be set")
	}
	if tx.Status != "completed" {
		t.Errorf("expected status 'completed', got '%s'", tx.Status)
	}
}

func TestCreateTransaction_InvalidAmount(t *testing.T) {
	_, ts := setup()
	defer ts.Close()

	body := `{"sender_id":"user1","receiver_id":"user2","amount":-10,"currency":"USD"}`
	req, _ := http.NewRequest("POST", ts.URL+"/transactions", bytes.NewBufferString(body))
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreateTransaction_UnsupportedCurrency(t *testing.T) {
	_, ts := setup()
	defer ts.Close()

	body := `{"sender_id":"user1","receiver_id":"user2","amount":50,"currency":"XYZ"}`
	req, _ := http.NewRequest("POST", ts.URL+"/transactions", bytes.NewBufferString(body))
	req.Header.Set("X-API-Key", apiKey)

	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreateTransaction_Unauthorized(t *testing.T) {
	_, ts := setup()
	defer ts.Close()

	body := `{"sender_id":"user1","receiver_id":"user2","amount":50,"currency":"USD"}`
	req, _ := http.NewRequest("POST", ts.URL+"/transactions", bytes.NewBufferString(body))
	// No API key

	resp, _ := http.DefaultClient.Do(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestGetTransaction_Success(t *testing.T) {
	_, ts := setup()
	defer ts.Close()

	// Create first
	body := `{"sender_id":"user1","receiver_id":"user2","amount":75,"currency":"EUR"}`
	req, _ := http.NewRequest("POST", ts.URL+"/transactions", bytes.NewBufferString(body))
	req.Header.Set("X-API-Key", apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, _ := http.DefaultClient.Do(req)

	var tx Transaction
	json.NewDecoder(resp.Body).Decode(&tx)

	// Now get it
	getReq, _ := http.NewRequest("GET", ts.URL+"/transaction?id="+tx.ID, nil)
	getReq.Header.Set("X-API-Key", apiKey)
	getResp, _ := http.DefaultClient.Do(getReq)

	if getResp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", getResp.StatusCode)
	}
}

func TestGetTransaction_NotFound(t *testing.T) {
	_, ts := setup()
	defer ts.Close()

	req, _ := http.NewRequest("GET", ts.URL+"/transaction?id=nonexistent-id", nil)
	req.Header.Set("X-API-Key", apiKey)
	resp, _ := http.DefaultClient.Do(req)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}
