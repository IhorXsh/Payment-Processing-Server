# Go Payment API

This project is a small payment processing service implemented in Go, with both REST and gRPC interfaces.

## Features

- REST endpoint: `POST /transactions` with amount, currency, sender/receiver IDs
- Validation: Amount must be positive and only supported currencies (USD, EUR, GBP) allowed
- gRPC service: `GetTransaction(id)` returns transaction details
- Concurrency-safe in-memory store (thread-safe)
- Basic API key authentication
- Unit tests included

## Setup Instructions

### Prerequisites
- Go 1.21+ installed
- `protoc` installed for gRPC generation (optional if using pre-generated files)

### Install dependencies
```bash
go mod tidy