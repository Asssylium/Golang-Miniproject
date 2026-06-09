# Tech Stack Documentation

## Project: Microservices for User, Team & Asset Management

---

## Overview

This project is implemented as four Go microservices communicating over REST HTTP and an asynchronous message bus. The design prioritises operational simplicity (a single `docker compose up` bootstraps the full system) while remaining pragmatically scalable.

---

## Core Language: Go 1.22

Go was selected because it provides first-class concurrency primitives (goroutines, channels) that map directly to the project's requirements — particularly the bulk-import worker pool in Stage 2. Its static binary compilation produces small Docker images (~10 MB scratch images), and its standard library covers most networking and encoding needs without heavy dependencies.

---

## API Protocol: REST over HTTP (Gin)

**Choice:** [Gin](https://github.com/gin-gonic/gin) v1.10

**Rationale:** REST is universally understood, easy to test with `curl`, and requires no client SDK generation. Gin was chosen over the standard library because it provides path-parameter routing (`/teams/:id/members/:userId`), middleware chaining (JWT auth, request logging), and multipart file upload support — all critical requirements here.

**Trade-offs vs GraphQL / gRPC:**
- *vs GraphQL:* GraphQL excels at flexible querying from a frontend, but its schema-first approach adds tooling overhead for a backend-only capstone. REST is simpler to reason about for CRUD-heavy domains.
- *vs gRPC:* gRPC provides strong typing and lower latency for high-throughput internal traffic, but requires code generation and is harder to test manually. At this scale, HTTP is sufficient and a future migration to gRPC for hot inter-service paths is a clean next step.

---

## Database: PostgreSQL 16 with GORM

**Choice:** Single PostgreSQL instance, one database per service (`auth_db`, `team_db`, `asset_db`, `audit_db`)

**Rationale:** The data model is inherently relational — users belong to teams, notes belong to folders, permissions reference both assets and users. PostgreSQL's foreign-key integrity, JSONB support (used for audit log payloads), and mature Go drivers made it the natural choice.

GORM was chosen for its `AutoMigrate` capability, which eliminates the need for manual migration scripts during early development. Repositories are defined as interfaces, so GORM can be swapped for raw `pgx` or a migration framework (e.g., `golang-migrate`) without touching service or handler layers.

**Trade-offs vs NoSQL:** A document store like MongoDB would simplify the asset permission model (embedding ACLs inside documents) but would sacrifice the referential integrity and complex join queries needed to answer "is this manager responsible for this member?" cheaply.

---

## Cache: Redis 7

**Choice:** [go-redis/v9](https://github.com/redis/go-redis)

**Three caching patterns used:**

1. **Token blacklist** (auth-service): Logged-out JWT tokens are stored with a TTL equal to their remaining validity. This provides stateless-token semantics with revocation.
2. **Team member cache** (team-service): `team:{id}:members` is invalidated on every `team.activity` event, preventing repeated DB hits for membership checks.
3. **Asset ACL cache** (asset-service): `asset:{type}:{id}:acl:{userID}` caches the resolved permission level per user per asset for 5 minutes. A write-through strategy ensures the cache is invalidated on every share/revoke operation.

**Trade-offs:** Redis adds operational overhead (another stateful service), but the reduction in database round-trips for permission checks on every request justifies it.

---

## Message Broker: RabbitMQ 3.13

**Choice:** [amqp091-go](https://github.com/rabbitmq/amqp091-go), fanout exchanges

**Rationale:** RabbitMQ provides reliable, ordered delivery with a built-in management UI (`localhost:15672`). Two exchanges are declared:
- `team.activity` — publishes team lifecycle events (`TEAM_CREATED`, `MEMBER_ADDED`, etc.)
- `asset.changes` — publishes asset mutations (`FOLDER_SHARED`, `NOTE_UPDATED`, etc.)

The audit-service subscribes to both via ephemeral, auto-deleted queues. Fanout topology means additional consumers (e.g., a notification service) can be added without changing publishers.

**Trade-offs vs Kafka:** Kafka provides persistent, replayable event logs — invaluable once the system needs event sourcing or stream processing. RabbitMQ was chosen here because its AMQP model is simpler to set up and its push-based delivery suits the audit-log use case. Migrating exchanges to Kafka topics in Stage 4+ would be a straightforward transport swap.

---

## Observability: Loki + Promtail + Grafana

All services log structured JSON to stdout via [Uber Zap](https://github.com/uber-go/zap). Promtail scrapes Docker container logs and ships them to Loki. Grafana provides a query UI accessible at `localhost:3000`.

**Trade-offs vs ELK (Elasticsearch + Logstash + Kibana):** Loki is significantly lighter on memory and storage because it indexes only log metadata (labels), not the full text. This makes it ideal for a local development environment while remaining production-grade for moderate log volumes.

---

## Authentication: JWT (HS256) + bcrypt

Passwords are hashed with bcrypt (cost factor 10). On login, a JWT is issued with a 24-hour expiry containing `user_id`, `username`, `email`, and `role` claims. All services share the same `JWT_SECRET` environment variable and validate tokens independently — no auth-service round-trip per request.

---

## Containerisation: Docker + Docker Compose

Multi-stage Dockerfiles produce ~15 MB Alpine images. A single `docker compose up` command bootstraps PostgreSQL, Redis, RabbitMQ, all four Go services, Loki, Promtail, and Grafana with health-check dependencies ensuring correct startup order.

---

## Future Improvements

The next bottleneck at scale would be the synchronous HTTP call from the asset-service to the team-service to resolve manager relationships on every access-control check. This would be re-architected by:
1. Publishing team membership snapshots to Redis on every `team.activity` event (already partially implemented with the team member cache).
2. Having the asset-service read from Redis directly, eliminating the synchronous HTTP hop entirely.
3. Long-term: moving to gRPC for all internal service-to-service calls to halve serialisation overhead.
