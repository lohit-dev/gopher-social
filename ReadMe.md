# gopher-social

An over-engineered social network backend in Go with users, posts, follows, likes, notifications and live updates. Postgres is the source of truth and also holds the job queue that workers run in the background. Redis keeps home timelines and rate limits. Two API servers sit behind a load balancer, and Prometheus and Grafana watch everything.

```mermaid
flowchart LR
    users([users]) --> lb[load balancer :8080]
    lb --> api1[API :8081]
    lb --> api2[API :8082]
    api1 --> pg[(Postgres<br/>the truth, job queue)]
    api2 --> pg
    api1 --> redis[(Redis<br/>timelines, limits)]
    api2 --> redis
    pg --> workers[workers]
    workers --> redis
```

## Stack

Go, chi, Postgres, Redis, goose, Swagger, Prometheus, Grafana, k6, Docker Compose.
