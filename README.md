# 🧭 Godex — Go Pokédex API

Godex is a **Pokédex backend API** built with **Go + Gin**, designed to demonstrate clean backend architecture, external API integration, and non-trivial business logic — **without over-engineering**.

This project uses **PokéAPI** as an external data source and adds its own domain logic such as favorites, caching, and evolution parsing.

---

## ✨ Features

### 🟢 Pokémon

* Get Pokémon by ID
* Automatic in-memory caching
* Clean domain response (not raw PokéAPI data)

### 🌱 Pokémon Evolution Path ⭐

* Parse Pokémon evolution chains
* Handle multi-branch evolution (e.g. Eevee)
* Convert deeply nested API data into a readable tree structure

### ❤️ Favorites (CRUD)

* Add Pokémon to favorites
* List all favorites
* Delete favorites
* Stored in memory (no database)

### 🩺 Health Check

* Simple health endpoint for service monitoring

---

## 🧱 Architecture Overview

```txt
Handler → Service (business logic) → External API / In-memory storage
```

**Design decisions**

* Service and repository are intentionally combined for simplicity
* No database in Phase 1
* External API logic is isolated in a client package
* Domain models are separated from API models

---

## 📁 Project Structure

```txt
godex/
├── main.go
├── go.mod
├── internal/
│   ├── pokemon/      # Pokémon domain + evolution logic
│   ├── favorite/     # Favorite CRUD (in-memory)
│   └── health/       # Health check
└── pkg/
    └── pokeapi/      # PokéAPI client
```

---

## 🔌 API Endpoints

### Pokémon

```http
GET /pokemon/{id}
GET /pokemon/{id}/evolution
```

### Favorites

```http
POST   /favorites
GET    /favorites
DELETE /favorites/{id}
```

### Health

```http
GET /health
```

---

## 📦 Example Responses

### Pokémon

```json
{
  "id": 25,
  "name": "pikachu",
  "height": 4,
  "weight": 60,
  "types": ["electric"]
}
```

### Evolution Path

```json
{
  "name": "pichu",
  "evolves_to": [
    {
      "name": "pikachu",
      "evolves_to": [
        {
          "name": "raichu"
        }
      ]
    }
  ]
}
```

---

## 🚀 Getting Started

### Requirements

* Go 1.22+

### Run locally

```bash
go mod tidy
go run main.go
```

Server will start at:

```
http://localhost:8080
```

---

## 🧠 Why This Project Exists

This project focuses on:

* Clean separation of concerns
* Realistic backend use cases
* External API integration
* Recursive data parsing
* Practical trade-offs (simplicity vs extensibility)

Pokémon is used as a **domain example**, but the architecture is **domain-agnostic** and reusable.

---

## 🔮 Possible Improvements

* Database-backed favorites (PostgreSQL)
* API versioning (`/api/v1`)
* Unit tests (service layer)
* Rate limiting
* Docker & Docker Compose

---


