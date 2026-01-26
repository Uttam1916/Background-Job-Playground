# Background Job Playground

A minimal background job processing system built with **Go**, **RabbitMQ (AMQP)**, and **PostgreSQL**.

This repository demonstrates how to:

* Offload work from HTTP requests
* Process jobs asynchronously
* Retry failed jobs with delay
* Permanently fail jobs using a Dead Letter Queue
* Track job state durably in a database

---

## Repository Structure

```
.
├── database/
│   └── schema.sql        # PostgreSQL schema
├── pub/
│   └── api.go            # HTTP API (job producer)
├── sub/
│   └── consumer.go       # Worker (consumer + retry + DLQ logic)
├── start.sh              # Start infrastructure
├── stop.sh               # Stop infrastructure
├── go.mod
├── go.sum
└── README.md
```

---

## High-Level Flow

```
HTTP API
  ↓
PostgreSQL (PENDING)
  ↓
RabbitMQ (jobs.exchange)
  ↓
jobs.queue
  ↓
Worker
  ├─ success → DONE
  ├─ failure → retry queue (TTL)
  └─ max retries → DLQ → FAILED_PERMANENT
```

---

## Components

### API (`pub/api.go`)

* Exposes `POST /jobs`
* Inserts a job row into PostgreSQL
* Publishes the job ID to RabbitMQ
* Returns immediately (no blocking work)

### Worker (`sub/consumer.go`)

* Consumes jobs from `jobs.queue`
* Processes jobs asynchronously
* Uses manual ACK / NACK
* Retries failed jobs using TTL-based retry queue
* Sends jobs to DLQ after max retry attempts
* Updates job status in PostgreSQL

### Database (`database/schema.sql`)

* Stores job lifecycle and retry attempts
* Acts as the source of truth for job state

---

## RabbitMQ Design

### Exchange

* `jobs.exchange` (direct)

### Queues

| Queue              | Purpose                     |
| ------------------ | --------------------------- |
| `jobs.queue`       | Main job processing         |
| `jobs.queue.retry` | Delayed retries (TTL-based) |
| `jobs.queue.dlq`   | Permanently failed jobs     |

### Routing Keys

* `jobs.process`
* `jobs.retry`
* `jobs.dlq`

---

## Job Lifecycle

```
PENDING → DONE
PENDING → FAILED_PERMANENT
```

Retry attempts are tracked in PostgreSQL.

---

## Requirements

* Go 1.21+
* Docker
* Docker Compose
* PostgreSQL client (`psql`)

---

## Setup & Running

### 1. Start Infrastructure

```bash
./start.sh
```

This starts:

* PostgreSQL on `localhost:5432`
* RabbitMQ on `localhost:5672`
* RabbitMQ Management UI on `http://localhost:15672`

RabbitMQ credentials:

```
guest / guest
```

---

### 2. Run the API

```bash
go run pub/api.go
```

API listens on:

```
http://localhost:8080
```

---

### 3. Run the Worker

```bash
go run sub/consumer.go
```

---

### 4. Submit a Job

```bash
curl -X POST http://localhost:8080/jobs
```

---

## Observing the System

### Check Job State

```bash
psql -h localhost -U postgres -d jobsdb
```

```sql
SELECT id, status, attempts FROM jobs ORDER BY id DESC;
```

### RabbitMQ UI

Open:

```
http://localhost:15672
```

You can observe message movement between:

* `jobs.queue`
* `jobs.queue.retry`
* `jobs.queue.dlq`

---

## Design Notes

* RabbitMQ handles message delivery, not job state
* PostgreSQL is the source of truth
* Retries are delayed using TTL + DLX
* Permanent failure is decided by application logic
* DLQ exists for visibility, not automatic recovery

---
