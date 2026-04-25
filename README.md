# Observability Prototype

Quick observability setup with Prometheus, Grafana, and a Gin app. The app exposes metrics on `/metrics`, Prometheus scrapes them, and Grafana visualizes what's happening.

## Endpoints

### GET /user/:id
Grabs user data, takes about 1-1.1 seconds.
```bash
curl http://localhost:5001/user/42
```
Returns `{"id": 42}`

### POST /user
Creates a user, pretty fast (200-210ms).
```bash
curl -X POST http://localhost:5001/user \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "name": "Alice"}'
```
Returns `{"id": 1, "name": "Alice"}`

### GET /metrics
Raw Prometheus metrics. Includes request counts and latency histograms.
```
http://localhost:5001/metrics
```

## Quick Start

Start the Go app:
```bash
go run main.go
```

Then fire up Prometheus and Grafana:
```bash
docker-compose up -d
```

### Generate some load

Hit it with GET requests:
```bash
for i in {1..50}; do
  curl http://localhost:5001/user/20 &
done
```

POSTs too:
```bash
for i in {1..50}; do
  curl -X POST http://localhost:5001/user \
    -H "Content-Type: application/json" \
    -d "{\"id\":$i,\"name\":\"user$i\"}" &
done
```

Then check the dashboards:
- Metrics: http://localhost:5001/metrics
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000

![Grafana](https://my-image-gallery.s3.ap-south-1.amazonaws.com/Screenshot+2026-04-25+at+18.28.30.png)

## Sample PromQL Queries

Request rate:
```
sum by (endpoint, method, status) (
  rate(http_requests_total[1m])
)
```

p95 latency:
```
histogram_quantile(
  0.95,
  sum by (le, endpoint, method) (
    rate(http_request_duration_seconds_bucket[5m])
  )
)
```

## How it Works

**Pull model** — Prometheus pulls metrics from the app via HTTP, not the other way around. No pushing data from the app.

**In-memory storage** — Metrics live in the app's memory. Middleware updates them on each request. Prometheus scrapes periodically. Everything resets when the app restarts.

**Labels** — Each unique combo of labels creates a separate time series. This app tracks `method` (GET/POST), `endpoint` (/user/:id, /user), and `status` codes.

Example: `http_requests_total{method="GET", endpoint="/user/:id", status="200"} 42`

## Todo

- System metrics (CPU, memory, disk) via Node Exporter
- Alertmanager for threshold alerts
- Custom metrics for business logic
