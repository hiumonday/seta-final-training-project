# High-Performance Blog API

A scalable blog API built with Go, featuring PostgreSQL, Redis caching, and Elasticsearch for full-text search.

## Quick Start

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`

## Tech Stack

- **Go** + Gin framework
- **PostgreSQL** with GIN indexes for array operations
- **Redis** for caching (Cache-Aside pattern)
- **Elasticsearch** for full-text search

## API Endpoints

### Health Check

```
GET /ping
```

### Posts

| Method | Endpoint                                 | Description                      |
| ------ | ---------------------------------------- | -------------------------------- |
| POST   | `/api/v1/posts`                          | Create new post                  |
| GET    | `/api/v1/posts/:id`                      | Get post by ID (cached)          |
| PUT    | `/api/v1/posts/:id`                      | Update post (invalidates cache)  |
| GET    | `/api/v1/posts/search-by-tag?tag=golang` | Search posts by tag (PostgreSQL) |
| GET    | `/api/v1/posts/search?q=query`           | Full-text search (Elasticsearch) |

## Examples

### Create Post

```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Getting Started with Go",
    "content": "Go is a powerful programming language...",
    "tags": ["golang", "programming", "backend"]
  }'
```

### Get Post (Cache-Aside)

```bash
curl http://localhost:8080/api/v1/posts/1
```

### Update Post (Cache Invalidation)

```bash
curl -X PUT http://localhost:8080/api/v1/posts/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Advanced Go Concepts",
    "content": "Updated content...",
    "tags": ["golang", "advanced"]
  }'
```

### Search by Tag (PostgreSQL GIN Index)

```bash
curl "http://localhost:8080/api/v1/posts/search-by-tag?tag=golang"
```

### Full-text Search (Elasticsearch)

```bash
curl "http://localhost:8080/api/v1/posts/search?q=programming"
```

## Key Features

- **Database Optimization**: GIN indexes on `tags[]` column for fast array searches
- **ACID Transactions**: Post creation with activity logging in single transaction
- **Cache-Aside Pattern**: Redis caching with 5-minute TTL
- **Cache Invalidation**: Automatic cache cleanup on updates
- **Full-text Search**: Elasticsearch integration with auto-indexing
- **Data Consistency**: Automatic sync between PostgreSQL and Elasticsearch

## Environment Variables

```env
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=blogdb

REDIS_ADDRESS=redis:6379
REDIS_PASSWORD=

ELASTICSEARCH_URL=http://elasticsearch:9200
```
