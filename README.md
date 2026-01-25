# Background Job Playground

A minimal but production-style **asynchronous background job system** built using **Go**, **RabbitMQ**, and **PostgreSQL**.

This project demonstrates how to decouple HTTP request handling from long-running work using message queues, retries, and persistent job state.

---

## Architecture Overview

The system consists of four main parts:

1. **HTTP API**

   * Accepts job requests via HTTP
   * Stores job metadata in PostgreSQL
   * Publishes job IDs to RabbitMQ

2. **RabbitMQ**

   * Routes jobs using a direct exchange
   * Handles retries via a TTL retry queue
   * Supports dead-letter routing

3. **Worker (Consumer)**

   * Consumes jobs from RabbitMQ
   * Simulates transient failures
   * Updates job status in PostgreSQL
   * Uses manual ACK/NACK for reliability

4. **PostgreSQL**

   * Stores job lifecycle state
   * Acts as the source of truth

---

## Job Lifecycle

1. Client sends `POST /jobs`
2. API inserts a job with status `PENDING`
3. API publishes job ID to RabbitMQ
4. Worker consumes the job
5. If processing fails:

   * Message is NACKed
   * Routed to retry queue
   * Waits for TTL
   * Re-queued for processing
6. If processing succeeds:

   * Database updated to `DONE`
   * Message ACKed and removed permanently

---

## RabbitMQ Topology

### Exchange

* `jobs.exchange` (direct, durable)

### Queues

* `jobs.queue`
  Main processing queue

* `jobs.queue.retry`
  Retry queue with TTL (delay before retry)

* `jobs.queue.dlq`
  Dead letter queue for permanent failures (not auto-used)

### Routing Keys

* `jobs.process` → main queue
* `jobs.retry` → retry queue
* `jobs.dlq` → dead letter queue

---

## Project Structure

```
Background-Job-Playground/
├── pub/
│   └── api.go           # HTTP API + publisher
├── sub/
│   └── consumer.go      # Worker / consumer
├── database/
│   └── schema.sql       # PostgreSQL schema
├── start.sh             # Starts RabbitMQ + Postgres
├── go.mod
├── go.sum
└── README.md
```

---

## Requirements

* Go 1.20+
* Docker
* curl (for testing)

---

## Setup and Run

### 1. Start infrastructure

This starts RabbitMQ and PostgreSQL in Docker and loads the schema.

```bash
./start.sh
```

RabbitMQ UI:

```
http://localhost:15672
username: guest
password: guest
```

PostgreSQL:

```
localhost:5432
user: postgres
password: postgres
database: jobsdb
```

---

### 2. Start the worker

Run in one terminal:

```bash
go run sub/consumer.go
```

---

### 3. Start the API

Run in another terminal:

```bash
go run pub/api.go
```

---

### 4. Submit jobs

```bash
curl -X POST localhost:8080/jobs
```

Each request queues a new background job.

---

## Inspecting State

### Check job status

```bash
docker exec -it postgres psql -U postgres -d jobsdb
```

```sql
SELECT id, status FROM jobs ORDER BY id;
```

### Check RabbitMQ queues

```bash
docker exec rabbitmq rabbitmqctl list_queues name messages
```

---

## Failure and Retry Behavior

* Jobs fail randomly (~33%) to simulate transient errors
* Failed jobs are sent to the retry queue
* Retry queue delays jobs using TTL
* Jobs are automatically re-queued for processing
* Successful jobs are ACKed and removed permanently
* Database reflects final job state

---

## Learning Outcomes

This project demonstrates:

* Asynchronous backend design
* Manual message acknowledgements
* Retry queues using TTL and dead lettering
* Separation of transport, execution, and persistence
* Real-world RabbitMQ routing patterns
* Safe background processing with Go

---

## License

MIT

---
