# Go Microservices — Order Processing Platform

Distributed order processing system built with Go, demonstrating production-grade microservice architecture, event-driven communication, and system design patterns.

## Architecture

```
                    ┌─────────────┐
                    │   Client    │
                    └──────┬──────┘
                           │ HTTP/WS/SSE
                    ┌──────▼──────┐
                    │   Gateway   │ JWT Auth, Rate Limiting (Redis)
                    └──┬───┬───┬──┘
              gRPC     │   │   │
         ┌─────────────┘   │   └─────────────┐
         ▼                 ▼                  ▼
  ┌──────────────┐  ┌──────────────┐  ┌───────────────┐
  │ Order Service│  │Payment Service│  │ Notification  │
  │              │  │              │  │   Service     │
  │ • State      │  │ • Circuit    │  │ • WebSocket   │
  │   Machine    │  │   Breaker   │  │ • SSE         │
  │ • Idempotency│  │ • Retry     │  │ • User Hub    │
  │ • Outbox     │  │ • Mock GW   │  │               │
  └──────┬───────┘  └──────┬──────┘  └───────┬───────┘
         │                 │                  │
         └────────┬────────┘                  │
                  │ NATS JetStream            │
                  ├───────────────────────────┘
                  │
         ┌────────▼────────┐        ┌──────────────┐
         │   PostgreSQL    │        │  Key Gen Svc  │
         │ (per-service DB)│        │  (Snowflake)  │
         └─────────────────┘        └──────────────┘
```

## Services

| Service | Port | gRPC | Role |
|---------|------|------|------|
| **Gateway** | 8080 | — | HTTP entry point, JWT auth, Redis rate limiting, gRPC-to-HTTP proxy |
| **Order** | 8081 | 9081 | Order lifecycle, idempotency keys, transactional outbox, state machine |
| **Payment** | 8082 | 9082 | Payment processing, circuit breaker, retry with backoff, mock gateway |
| **Notification** | 8083 | — | Real-time delivery via WebSocket/SSE, user-scoped hub |
| **KeyGen** | — | 9084 | Distributed unique ID generation (Snowflake-inspired) |

## System Design Patterns

### Idempotency Keys
Server-generated keys with `SELECT ... FOR UPDATE`. Prevents duplicate operations on network retries. Cached responses returned for repeated requests.

### Transactional Outbox
Domain events written in the same database transaction as business data. Separate relay process polls with `SKIP LOCKED` and publishes to NATS. Guarantees eventual delivery without dual-write inconsistency.

### Circuit Breaker
Wraps external payment gateway calls. State machine: Closed → Open (after 5 failures) → Half-Open (after 30s) → Closed (after 2 successes). Prevents cascading failures.

### Retry with Exponential Backoff
Payment charges retried with `baseSleep × 2^attempt + jitter`. Respects context cancellation. Combined with circuit breaker: retries inside breaker.

### Event-Driven Choreography
No orchestrator. Services react to events autonomously via NATS JetStream:
```
order.created → Payment processes charge
payment.completed → Order marks paid, Notification sends WS/SSE
payment.failed → Order marks failed, Notification alerts user
```

### Event Envelope
All events wrapped with ID, Type, Version, Source, Timestamp for routing, deduplication, and schema evolution.

### State Machine
Order status transitions enforced in domain layer:
```
Pending → Confirmed → Processing → Paid
                                  → Failed
Pending → Cancelled
Confirmed → Cancelled
```

### Hub Pattern (WebSocket/SSE)
User-scoped connection management. JWT identifies user on connect. Notifications routed only to the target user's connections.

## Stack

- **Go 1.25+** — all services
- **gRPC** — synchronous inter-service communication
- **NATS JetStream** — asynchronous event streaming with persistence
- **PostgreSQL** — per-service databases (data isolation)
- **Redis** — distributed rate limiting (token bucket via Lua script)
- **Docker Compose** — full infrastructure

## Quick Start

```bash
# Start infrastructure + all services
docker compose up -d

# Generate a JWT for testing (replace secret)
# In practice, an auth service would issue tokens

# Create an order
KEY=$(curl -s http://localhost:8080/api/v1/keygen?prefix=idk | jq -r '.id')
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Idempotency-Key: $KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user_1",
    "items": [
      {"product_id": "prod_1", "name": "Widget", "quantity": 2, "price_cents": 1500}
    ]
  }'

# Watch real-time notifications
curl -N http://localhost:8083/sse \
  -H "Authorization: Bearer $TOKEN"

# Check health
curl http://localhost:8080/healthz
```

## Project Structure

```
cmd/                          # Service entry points
├── gateway/main.go
├── order/main.go
├── payment/main.go
├── notification/main.go
└── keygen/main.go

internal/                     # Private application code
├── gateway/                  # JWT auth, rate limit, gRPC proxy, health
├── order/
│   ├── domain/               # Order entity, state machine, repository interface
│   ├── app/                  # Use cases: create, confirm, cancel, handle payment
│   ├── infra/                # PostgreSQL repo, NATS publisher, KeyGen client
│   ├── api/                  # HTTP handlers, DTOs, mappers, validators
│   └── outbox/               # Transactional outbox writer + relay
├── payment/
│   ├── domain/               # Payment entity, gateway interface
│   ├── app/                  # Process payment use case
│   └── infra/                # PostgreSQL, mock gateway, circuit breaker, retry
├── notification/
│   ├── domain/               # Notification types, channel interface
│   └── infra/                # Hub, WebSocket, SSE, NATS subscriber, stubs
└── keygen/
    ├── domain/               # Generator interface
    └── infra/                # Snowflake implementation, gRPC server

pkg/                          # Shared packages
├── types/                    # OrderID, PaymentID, UserID, Money
├── errors/                   # DomainError with codes, sentinels
├── events/                   # Envelope, Publisher interface
├── middleware/               # Logging (slog), recovery, request ID
└── pagination/               # Generic Page/PageResult[T]

proto/                        # gRPC service definitions
├── common/v1/pagination.proto
├── keygen/v1/keygen.proto
├── order/v1/order.proto
└── payment/v1/payment.proto

migrations/                   # Per-service SQL schemas
├── order/                    # orders, outbox, idempotency_keys
└── payment/                  # payments
```

## Architecture Principles

- **Hexagonal Architecture** — domain layer has zero external dependencies, infrastructure implements domain interfaces
- **Dependency Inversion** — services depend on interfaces defined in domain, implementations injected in `main()`
- **DTO ↔ Domain separation** — external DTOs (snake_case JSON) at API boundary, internal domain models with Go types
- **Type safety** — `OrderID`, `PaymentID`, `UserID`, `Money` as named types prevent accidental mixing
- **Error wrapping** — `fmt.Errorf("context: %w", err)` at every layer for full trace chains
- **Per-service databases** — true data isolation, no shared tables between services

## Development

```bash
make proto          # Regenerate gRPC code
make build          # Build all services to bin/
make test           # Run all tests
make test-coverage  # Generate coverage report
make lint           # Run golangci-lint
make docker-up      # Start with Docker Compose
make docker-down    # Stop
```

## Testing

Tests cover domain logic, infrastructure patterns, and shared packages:
- State machine transitions (valid and invalid)
- Circuit breaker state transitions
- Retry with backoff and cancellation
- Hub user-scoped delivery
- Snowflake ID uniqueness under concurrency
- Money arithmetic and JSON serialization
- Domain error wrapping and matching
