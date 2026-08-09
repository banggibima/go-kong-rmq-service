# kong-rmq-service

Modul: `github.com/banggibima/kong-rmq-service`

Skeleton microservice Go dengan stack: **Kong** (API Gateway) + **REST API** (gorilla/mux) + **GORM MySQL** + **Redis** (cache) + **RabbitMQ** (event async) + **ELK** (log terpusat via Elasticsearch + Filebeat + Kibana).

Struktur mengikuti pola **Clean Architecture** dengan alur ketergantungan satu arah:

```
delivery (http / consumer) → usecase → repository (mysql / redis / rabbitmq)
```

dengan `domain` sebagai kontrak (interface + model) antar layer.

---

## Arsitektur

```mermaid
flowchart LR
    subgraph client["CLIENT"]
        C[Client]
    end

    subgraph gateway["KONG API GATEWAY :8000"]
        K[plugins:<br/>correlation-id · rate-limiting<br/>request-transformer]
    end

    subgraph service["kong-rmq-service :8080"]
        subgraph delivery["DELIVERY (http / consumer)"]
            H[RequestIDMiddleware →<br/>LoggingMiddleware → Handler]
            CONSUMER[Consumer RabbitMQ<br/>ack/nack async]
        end

        subgraph uc["USECASE"]
            U[business logic + orchestration]
        end

        subgraph repo["REPOSITORY"]
            RM[REPOSITORY MYSQL<br/>GORM · source of truth]
            RR[REPOSITORY REDIS<br/>cache-aside · TTL 10 mnt]
            RQ[REPOSITORY RABBITMQ<br/>publish event async]
        end
    end

    subgraph infra["INFRASTRUKTUR"]
        MYSQL[(MySQL)]
        REDIS[(Redis)]
        RMQ{{RabbitMQ<br/>topic exchange: kong_rmq_service.exchange<br/>queue: kong_rmq_service.example.queue}}
        ES[(Elasticsearch)]
        KB[Kibana]
        FB[Filebeat]
    end

    C -->|"/micro/kong-rmq-service/*"| K
    K -->|"/micro/kong-rmq-service/*"| H
    H --> U
    U --> RM
    U --> RR
    U --> RQ
    RM --> MYSQL
    RR --> REDIS
    RQ -->|routing_key: example.created| RMQ
    RMQ -.->|consume| CONSUMER
    CONSUMER --> U

    subgraph observability["LOGGING PIPELINE"]
        direction LR
        SVC[stdout JSON] --> FB --> ES --> KB
    end
    SVC -.- service
```

### Diagram ASCII (detail)

```
                          ┌────────────────────────────────────────────────────────────┐
                          │                          CLIENT                            │
                          └────────────────────────────┬───────────────────────────────┘
                                                       │
                                                       ▼
                          ┌────────────────────────────────────────────────────────────┐
                          │                    KONG API GATEWAY                        │
                          │  :8000  (DB-less, declarative config)                      │
                          │  plugins: correlation-id · rate-limiting · request-          │
                          │           transformer                                       │
                          └────────────────────────────┬───────────────────────────────┘
                                                       │ /micro/kong-rmq-service/*
                                                       ▼
                          ┌────────────────────────────────────────────────────────────┐
                          │                 HTTP DELIVERY (gorilla/mux)                │
                          │   RequestIDMiddleware → LoggingMiddleware → Handler         │
                          └────────────────────────────┬───────────────────────────────┘
                                                       ▼
                          ┌────────────────────────────────────────────────────────────┐
                          │                        USECASE                             │
                          │               business logic + orchestration                │
                          └───────┬────────────────────┬────────────────────┬───────────┘
                                  │                    │                    │
                    ┌─────────────┴──────┐  ┌──────────┴──────────┐  ┌─────┴───────────────────┐
                    │ REPOSITORY MYSQL   │  │ REPOSITORY REDIS    │  │ REPOSITORY RABBITMQ     │
                    │ (GORM, sumber      │  │ (cache-aside,       │  │ (publish event          │
                    │  kebenaran data)   │  │  TTL 10 menit)      │  │  example.created)       │
                    └─────────────┬──────┘  └──────────┬──────────┘  └─────┬───────────────────┘
                                  │                    │                    │
                                  ▼                    ▼                    ▼
                          ┌─────────────┐      ┌───────────┐      ┌─────────────────────┐
                          │    MySQL    │      │   Redis   │      │  RABBITMQ (broker)   │
                          └─────────────┘      └───────────┘      │  exchange: topic     │
                                                                  └───────────┬─────────┘
                                                                              │ routing_key:
                                                                              │ example.created
                                                                              ▼
                          ┌────────────────────────────────────────────────────────────┐
                          │                 CONSUMER (goroutine terpisah)              │
                          │         men-consume queue → proses async (ack/nack)        │
                          └────────────────────────────────────────────────────────────┘

  Logging pipeline (semua proses di atas):
  Service (stdout JSON) ──► Filebeat ──► Elasticsearch ──► Kibana
```

### Diagram layer

```
┌─────────────────────────────────────────────────────────────┐
│ app/                                                         │
│  ├── constants/        → konstanta header, code, status      │
│  ├── domain/           → KONTAK antar layer (interface +     │
│  │                        model) — tidak boleh import layer  │
│  │                        lain                               │
│  ├── modules/          → init & wiring infrastruktur         │
│  │                        (MySQL, Redis, RabbitMQ, Viper)    │
│  └── features/         → implementasi per fitur              │
│       └── <fitur>/                                            │
│            ├── delivery/                                     │
│            │    ├── http/       → handler, route, middleware │
│            │    └── consumer/   → worker RabbitMQ (async)    │
│            ├── usecase/         → business logic             │
│            └── repository/                                   │
│                 ├── mysql/      → query GORM                 │
│                 ├── redis/      → cache-aside                │
│                 └── rabbitmq/   → publish event              │
└─────────────────────────────────────────────────────────────┘
```

**Aturan ketergantungan:**

| Layer            | Boleh pakai                            | Tidak boleh                                  |
|------------------|----------------------------------------|----------------------------------------------|
| `delivery/http`  | `usecase` (via interface domain)       | repository langsung                          |
| `delivery/consumer` | `domain` + `logger`                  | usecase lain / repository langsung           |
| `usecase`        | repository (via interface domain)      | detail implementasi repo (gorm/redis/amqp)   |
| `repository`     | driver (gorm, redis, amqp) + `domain`  | usecase / delivery                           |
| `domain`         | tidak ada (hanya model + interface)    | semua layer lain (supaya bebas cyclic import)|

---

## Struktur Folder

```
kong-rmq-service/
├── main.go                          # entry point: wiring semua dependency + graceful shutdown
├── config/
│   └── env.json                     # semua konfigurasi (hot-reload via viper + fsnotify)
├── Dockerfile
├── docker-compose.yml               # full stack: app, kong, mysql, redis, rabbitmq, ELK
├── kong/
│   ├── kong.yml                     # declarative config Kong (DB-less mode)
│   └── filebeat.yml                 # config Filebeat → Elasticsearch → Kibana
├── pkg/
│   ├── logger/                      # logger JSON terstruktur (siap ditarik Kibana)
│   └── response/                    # envelope response standar
└── app/
    ├── constants/
    │   └── common.go                # header keys, response codes, status entity
    ├── domain/
    │   └── example_domain/          # interface + model (kontrak antar layer)
    ├── modules/
    │   ├── config.go                # InitInfra: init semua koneksi + ReconnectAll
    │   ├── viper.go                 # load config + hot-reload
    │   ├── mysql.go                 # init GORM + connection pool
    │   ├── redis.go                 # init redis.Client + pool
    │   └── rabbitmq.go              # init conn/channel + declare exchange/queue/bind
    └── features/
        └── example/
            ├── delivery/
            │   ├── http/
            │   │   ├── handler.go           # handler Create / GetByID / List + routes
            │   │   ├── health_handler.go    # GET /healthz
            │   │   └── middleware.go        # RequestIDMiddleware, LoggingMiddleware
            │   └── consumer/
            │       └── example_consumer.go  # consume queue "example.created"
            ├── usecase/
            │   └── example_usecase.go       # business logic + cache-aside + publish event
            └── repository/
                ├── mysql/                   # Insert, FindByID, FindAll (GORM)
                ├── redis/                   # Get, Set, Invalidate (cache TTL 10 mnt)
                └── rabbitmq/                # PublishExampleCreated (topic exchange)
```

---

## Alur Request

### Sinkron (HTTP)

```
Client → Kong (:8000)
  ├─ plugin correlation-id → inject X-Request-Id (uuid)
  ├─ plugin rate-limiting → 60 request/menit
  └─ plugin request-transformer → inject X-Authenticated-Userid
        ↓
app (:8080) → RequestIDMiddleware (reuse X-Request-Id kalau ada)
           → LoggingMiddleware (catat method, path, duration_ms)
           → Handler (parse & validate request)
           → Usecase
                ├─ Create:  MySQL Insert → publish event async (goroutine)
                ├─ GetByID: cache-aside (Redis dulu, miss → MySQL → set cache)
                └─ List:    MySQL FindAll (limit/offset, default 20)
           → response envelope {code, message, data}
```

### Asinkron (Event-driven)

```
POST /example sukses
   ↓
usecase.Create
   ├─ insert ke MySQL (source of truth)
   └─ goroutine → publisher.PublishExampleCreated
                    ↓
              RabbitMQ (exchange topic: kong_rmq_service.exchange
                        routing_key:   example.created)
                    ↓
              Queue: kong_rmq_service.example.queue (durable)
                    ↓
              Consumer (goroutine terpisah dari HTTP server)
                 ├─ json.Unmarshal → log event diterima
                 ├─ ack manual (auto-ack=false, prefetch 10)
                 └─ nack tanpa requeue kalau parse gagal
```

### Observability (Logging)

```
Semua log → JSON ke stdout
    ↓
Filebeat (tail log container, decode JSON field)
    ↓
Elasticsearch (index: kong-rmq-service-YYYY.MM.DD)
    ↓
Kibana (visualisasi, trace request_id per request)
```

---

## Konfigurasi (`config/env.json`)

| Key                           | Contoh                                | Keterangan                              |
|-------------------------------|---------------------------------------|-----------------------------------------|
| `app.name`                    | `kong-rmq-service`                    | nama service                            |
| `app.port`                    | `8080`                                | port HTTP server                        |
| `app.env`                     | `development`                         | environment                             |
| `app.log_level`               | `info`                                | level logger (debug/info/warn/error)    |
| `mysql.host` / `port` / `user`| `mysql` / `3306` / `root`             | koneksi MySQL                           |
| `mysql.db_name`               | `kong_rmq_service`                    | satu microservice = satu database       |
| `mysql.max_open_conn`         | `20`                                  | max koneksi terbuka GORM                |
| `redis.host` / `port` / `db`  | `redis` / `6379` / `0`                | koneksi Redis                           |
| `redis.pool_size`             | `30`                                  | ukuran pool Redis                       |
| `rabbitmq.url`                | `amqp://guest:guest@rabbitmq:5672/`   | koneksi AMQP                            |
| `rabbitmq.exchange`           | `kong_rmq_service.exchange`           | nama exchange (topic, durable)          |
| `rabbitmq.queue`              | `kong_rmq_service.example.queue`      | queue tujuan                            |
| `rabbitmq.routing_key`        | `example.created`                     | routing key bind                        |
| `rabbitmq.prefetch_count`     | `10`                                  | batch pesan per consumer                |
| `http_client.timeout_seconds` | `10`                                  | timeout HTTP client                     |

> Config didukung **hot-reload**: jika `config/env.json` berubah, Viper otomatis memanggil `ReconnectAll()` untuk me-reconnect MySQL/Redis/RabbitMQ tanpa restart service.

---

## Response Envelope

Semua endpoint memakai format standar:

```json
{
  "code": "00",
  "message": "success",
  "data": { }
}
```

| Method | Code  | HTTP Status | Keterangan            |
|--------|-------|-------------|-----------------------|
| `Success`  | `00` | 200 | berhasil               |
| `Created`  | `00` | 201 | data dibuat            |
| `BadRequest` | `400` | 400 | request tidak valid  |
| `NotFound` | `404` | 404 | data tidak ditemukan   |
| `InternalError` | `500` | 500 | error server        |

---

## API Endpoints

Route utama berada di prefix `/micro/kong-rmq-service` (aturan `micro/[nama-micro]/[fungsi]/[version]?`).

| Method | Path                                    | Fungsi              |
|--------|-----------------------------------------|---------------------|
| GET    | `/healthz`                              | health check (Kong / orchestrator) |
| POST   | `/micro/kong-rmq-service/example`       | buat Example baru   |
| GET    | `/micro/kong-rmq-service/example`       | list Example (limit, offset) |
| GET    | `/micro/kong-rmq-service/example/{id}`  | get Example by ID (cache-aside) |

### Contoh request

```bash
# Create
curl -X POST http://localhost:8000/micro/kong-rmq-service/example \
  -H "Content-Type: application/json" \
  -d '{"name":"contoh data"}'

# Get by ID
curl http://localhost:8000/micro/kong-rmq-service/example/1

# List
curl "http://localhost:8000/micro/kong-rmq-service/example?limit=10&offset=0"

# Health
curl http://localhost:8000/healthz
```

---

## Menjalankan (Docker Compose)

```bash
docker compose up --build
```

Endpoint yang tersedia setelah semua container up:

| Service | URL |
|---|---|
| API (lewat Kong) | http://localhost:8000/micro/kong-rmq-service/example |
| API (langsung, debug) | http://localhost:8080/micro/kong-rmq-service/example |
| Health (lewat Kong) | http://localhost:8000/healthz |
| Kong Admin API | http://localhost:8001 |
| RabbitMQ Management | http://localhost:15672 (guest/guest) |
| Kibana | http://localhost:5601 |
| Elasticsearch | http://localhost:9200 |

### Setup index pattern di Kibana

Setelah beberapa request masuk (sehingga Filebeat sudah mengirim log), buka Kibana → **Stack Management → Index Patterns** → buat pattern `kong-rmq-service-*`, gunakan field `@timestamp`.

---

## Menjalankan Lokal (tanpa Docker, untuk development)

Butuh MySQL, Redis, RabbitMQ jalan lokal, lalu sesuaikan host di `config/env.json` (misal `127.0.0.1`), kemudian:

```bash
go mod tidy
go run main.go
```

---

## Aturan Standar (konvensi micro-template)

- Routing: `micro/[nama-micro]/[fungsi]/[version]?`
- Satu microservice = satu database. Butuh data service lain → lewat API, bukan query langsung.
- Penamaan: folder/file `snake_case`, variabel `camelCase`, constant `SCREAMING_CASE`, func/type public `PascalCase`.
- Datetime response ke client selalu format RFC 3339.
- Setiap layer idealnya punya unit test (mock interface dari `domain`).

---

## Menambah Fitur Baru

1. Buat model + interface di `app/domain/<nama_fitur>_domain/`.
2. Implementasikan repository di `app/features/<nama_fitur>/repository/{mysql,redis,rabbitmq}`.
3. Implementasikan usecase di `app/features/<nama_fitur>/usecase/`.
4. Buat handler + route di `app/features/<nama_fitur>/delivery/http/`.
5. Registrasi di `main.go` (import + instantiate + `RegisterRoutes`).
6. Tambahkan route baru di `kong/kong.yml` kalau perlu exposure/plugin berbeda.

---

## Stack

| Komponen | Teknologi |
|---|---|
| Bahasa | Go 1.25 |
| HTTP Router | gorilla/mux |
| ORM | GORM (MySQL driver) |
| Cache | Redis (go-redis/v8) |
| Message Broker | RabbitMQ (amqp091-go, topic exchange) |
| API Gateway | Kong (DB-less, declarative config) |
| Logging | logrus JSON + Filebeat + Elasticsearch + Kibana |
| Config | viper + fsnotify (hot-reload) |
| Container | Docker / Docker Compose |
