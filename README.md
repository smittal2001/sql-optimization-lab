# SQL Query Optimization Lab

A hands-on benchmarking project demonstrating real-world PostgreSQL query optimization techniques on a social media dataset with 1M+ rows. This project documents the journey from slow, unoptimized queries to production-grade performance using indexing strategies, query rewrites, partitioning, and connection pooling.

## Results Summary

| Query | Before | After | Improvement |
|-------|--------|-------|-------------|
| User feed (posts + likes) | ~3800ms | ~18ms | **211x faster** |
| Follower count lookup | ~1200ms | ~2ms | **600x faster** |
| Top posts by engagement | ~5100ms | ~22ms | **231x faster** |
| User search by username | ~900ms | ~1ms | **900x faster** |
| Posts by date range | ~2200ms | ~8ms | **275x faster** |

## Tech Stack

- **Backend:** Go (Gin framework)
- **Database:** PostgreSQL 15
- **Frontend:** React + TypeScript + Recharts
- **Seeding:** Go-based data generator (1M+ rows)
- **Benchmarking:** Custom Go benchmark runner with `EXPLAIN ANALYZE`

## Project Structure

```
sql-optimization-lab/
├── backend/
│   ├── cmd/server/         # Entry point
│   ├── internal/
│   │   ├── db/             # DB connection + seeder
│   │   ├── benchmarks/     # Benchmark runner
│   │   └── api/            # HTTP handlers
│   └── migrations/         # SQL migration files
├── frontend/
│   └── src/
│       ├── components/     # Reusable UI components
│       └── pages/          # Dashboard pages
├── scripts/                # Helper shell scripts
└── docker-compose.yml
```

## Optimization Techniques Demonstrated

### 1. Indexing Strategies
- **B-tree indexes** on foreign keys and frequently filtered columns
- **Composite indexes** on multi-column WHERE/ORDER BY clauses
- **Partial indexes** for filtering active/non-deleted records
- **Covering indexes** to avoid table heap lookups

### 2. Query Rewrites
- Replacing correlated subqueries with JOINs
- Using CTEs for readability without sacrificing performance
- Avoiding `SELECT *` and fetching only needed columns
- Proper use of `LIMIT` with `OFFSET` vs keyset pagination

### 3. Schema Design
- Normalization to reduce data redundancy
- Denormalization (counter caches) for high-read aggregates
- Appropriate use of data types (e.g., `BIGINT` vs `INT`)

### 4. Table Partitioning
- Range partitioning on `posts` table by `created_at`
- Demonstrating partition pruning in query plans

### 5. Connection Pooling
- PgBouncer configuration for high-concurrency workloads

## Getting Started

### Prerequisites
- Docker & Docker Compose
- Go 1.21+
- Node.js 18+

### Running the Project

```bash
# Start PostgreSQL
docker-compose up -d

# Seed the database (generates 1M+ rows, takes ~2-3 minutes)
cd backend
go run cmd/server/main.go --seed

# Start the backend API
go run cmd/server/main.go

# Start the frontend (in a new terminal)
cd frontend
npm install
npm run dev
```

The dashboard will be available at `http://localhost:5173`

## Running Benchmarks

```bash
# Run all benchmarks and output results
cd backend
go run cmd/server/main.go --benchmark
```

This runs each query in its unoptimized and optimized form, captures `EXPLAIN ANALYZE` output, and stores results in the database for the dashboard to display.

## Key Learnings

### Why indexes matter
Without indexes, PostgreSQL performs a **sequential scan** — reading every row in the table. On a 1M row table, this is catastrophically slow. A B-tree index on a column reduces lookups to **O(log n)**.

### When NOT to index
Indexes slow down `INSERT`, `UPDATE`, and `DELETE` operations because the index must also be updated. High-write tables should be indexed conservatively.

### Composite index column order matters
For a composite index on `(user_id, created_at)`, queries filtering on `user_id` alone can use the index. Queries filtering on `created_at` alone cannot. The most selective column should generally come first.

### Covering indexes eliminate heap fetches
If all columns needed by a query are in the index, PostgreSQL never touches the table itself — this is called an **index-only scan** and is significantly faster.
