# Automated Real Estate Data Aggregation Platform

A distributed microservice-based platform for automated scraping, intelligent semantic deduplication, and price monitoring of real estate listings across multiple portals.

## Problem & Solution
Real estate listings are heavily fragmented across multiple portals (e.g., Kufar.by, Realt.by) with inconsistent descriptions, missing price histories, and frequent duplicates. Traditional monolithic scrapers are easily blocked and lack semantic duplicate detection.

This platform solves this using a fault-tolerant, event-driven architecture of 11 microservices combining high-concurrency Go scrapers, asynchronous data pipelines, and fine-tuned ML embeddings for vector similarity search.

## System Architecture
<img width="2114" height="1326" alt="System Architecture" src="https://github.com/user-attachments/assets/19bc9221-2f8a-4a06-a321-dee3fdb8b0d9" />

### Microservices Overview
| Service | Responsibility | Tech & Protocols |
| :--- | :--- | :--- |
| **`api-gateway`** | Unified entry point, routing | Go, REST |
| **`authentication-service`** | Auth, Access/Refresh tokens & revocation | Go, PostgreSQL, Redis, REST |
| **`task-service`** | Job tracking & real-time progress streaming (SSE) | Go, PostgreSQL, RabbitMQ, REST |
| **`actualization-service`** | Data update orchestration & hybrid Saga coordination | Go, PostgreSQL, RabbitMQ, gRPC, REST |
| **`realt-parser-service`** | Realt.by scraper worker with Circuit Breaker fallback | Go, PostgreSQL, RabbitMQ, gRPC |
| **`kufar-parser-service`** | Kufar.by scraper worker with Circuit Breaker fallback | Go, PostgreSQL, RabbitMQ, gRPC |
| **`fetcher-service`** | Centralized gRPC gateway with rotating proxy pool | Go, gRPC |
| **`datalake-service`** | Raw version storage & content-hashing filter | Go, MongoDB, RabbitMQ |
| **`normalization-service`** | Text normalization & semantic embedding generation | Python, RabbitMQ |
| **`storage-service`** | Relational data mart & vector deduplication | Go, PostgreSQL (`pgvector`), RabbitMQ, gRPC |
| **`favorites-service`** | User saved listings & watchlist management | Go, PostgreSQL, gRPC, REST |

### Key Architectural Highlights
* **Clean Design:** Built following **Clean Architecture (Ports & Adapters)**, **DDD**, and the **Database-per-Service** pattern.
* **Event-Driven ETL & Saga:** Asynchronous pipeline via **RabbitMQ** implementing a hybrid **Saga** pattern with delayed retries for zero data loss.
* **Anti-Blocking Go Scrapers:** High-concurrency Go scrapers (`realt-parser-service`, `kufar-parser-service`) calling `fetcher-service` (proxy-pool gateway) over gRPC, equipped with the Circuit Breaker pattern to automatically fall back to rate-limited local scraping if proxies fail.
* **Content Pre-Hashing:** `datalake-service` hashes listing content to filter out unchanged items before hitting expensive ML inference.
* **Observability:** Containerized with **Docker Compose**; all container `stdout` logs flow through the Docker **Fluentd Logging Driver** -> **Fluent Bit** -> **Elasticsearch** -> **Kibana (EFK stack)**.
* **Frontend:** React + TypeScript SPA featuring real-time background job monitoring via **Server-Sent Events (SSE)**.

## Testing & ML Deduplication Results

### ML Model Evaluation (`multilingual-e5-base`)
Fine-tuned on 3,000 real estate listing pairs to adapt semantic embeddings to local market terminology:

| Metric | Base Model | Fine-Tuned Model | Improvement |
| :--- | :---: | :---: | :---: |
| **Accuracy@1** | 80.89% | **96.22%** | `+15.33%` |
| **Accuracy@5** | 91.56% | **98.22%** | `+6.67%` |
| **MRR@10** | 85.62% | **96.98%** | `+11.36%` |
| **NDCG@10** | 87.87% | **97.39%** | `+9.52%` |
