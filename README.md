# Fintech Payment API (Go)

A simple REST API simulating a payment processing service.

## Run

```bash
go mod init payment-api
go get github.com/google/uuid
go run main.go
```

## Endpoints

### POST /transactions
Create a new transaction.

**Header:** `X-API-Key: secret-api-key-123`

```bash
curl -X POST http://localhost:8080/transactions \
  -H "X-API-Key: secret-api-key-123" \
  -H "Content-Type: application/json" \
  -d '{"sender_id":"user1","receiver_id":"user2","amount":100.50,"currency":"USD"}'
```

**Response:**
```json
{
  "id": "uuid-here",
  "sender_id": "user1",
  "receiver_id": "user2",
  "amount": 100.50,
  "currency": "USD",
  "status": "completed",
  "created_at": "2024-01-01T12:00:00Z"
}
```

### GET /transaction?id=<id>
Get a transaction by ID.

```bash
curl http://localhost:8080/transaction?id=your-transaction-id \
  -H "X-API-Key: secret-api-key-123"
```

## Supported Currencies
`USD`, `EUR`, `GBP`, `UAH`

## Run Tests

```bash
go test ./... -v
```

## Validation Rules
- Amount must be greater than 0
- Currency must be supported
- sender_id and receiver_id are required
- API key required in header `X-API-Key`
