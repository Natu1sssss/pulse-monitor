# Pulse

Real-time monitoring and alerting system for microservices infrastructure.

## Features

- **Service Health Monitoring** — Track uptime, latency, and error rates
- **Real-time Dashboards** — WebSocket-powered live metrics visualization
- **Alerting System** — Configurable thresholds with multiple notification channels
- **Metrics Aggregation** — Time-series data with automatic rollups
- **REST API** — Full-featured API for integration with CI/CD pipelines

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Agents    │────▶│   Pulse     │────▶│  PostgreSQL │
│  (Services) │     │   Server    │     │ + TimescaleDB│
└─────────────┘     └──────┬──────┘     └─────────────┘
                          │
                   WebSocket│
                          ▼
                   ┌─────────────┐
                   │   Web UI    │
                   │   (React)   │
                   └─────────────┘
```

## Tech Stack

### Backend
- Go 1.21+
- Chi router
- pgx (PostgreSQL driver)
- gorilla/websocket

### Frontend
- React 18
- TypeScript
- Recharts (visualization)
- TanStack Query

### Infrastructure
- PostgreSQL 15 + TimescaleDB
- Docker & Docker Compose
- Nginx (reverse proxy)

## Quick Start

```bash
# Clone and start
git clone <repo>
cd pulse
docker-compose up -d

# Access
# Web UI: http://localhost:3000
# API: http://localhost:8080/api/v1
```

## Project Structure

```
pulse/
├── cmd/
│   └── server/          # Application entrypoint
├── internal/
│   ├── api/             # HTTP handlers
│   ├── config/          # Configuration
│   ├── domain/          # Business entities
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   └── websocket/       # Real-time communication
├── migrations/          # Database migrations
├── web/                 # React frontend
├── docker-compose.yml
└── Dockerfile
```

## API Reference

### Services

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/services` | List all services |
| POST | `/api/v1/services` | Register new service |
| GET | `/api/v1/services/:id` | Get service details |
| DELETE | `/api/v1/services/:id` | Remove service |

### Metrics

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/metrics` | Push metrics batch |
| GET | `/api/v1/metrics/:service_id` | Query metrics |

### Alerts

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/alerts` | List alerts |
| POST | `/api/v1/alerts/rules` | Create alert rule |
| PUT | `/api/v1/alerts/rules/:id` | Update rule |

## Configuration

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | - | PostgreSQL connection string |
| `PORT` | 8080 | Server port |
| `WS_PORT` | 8081 | WebSocket port |
| `LOG_LEVEL` | info | Logging level |

## License

MIT
