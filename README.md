<p align="center">
  <h1 align="center">🚀 API Sentry</h1>
  <p align="center">
    Production-Ready API Management & Analytics Platform
  </p>
</p>

---

## 📌 Overview

**API Sentry** is a production-grade full-stack API management and monitoring platform built with Go, PostgreSQL, Redis, and Next.js.

It provides secure authentication, API key management, role-based access control (RBAC), configurable rate limiting, and real-time analytics for monitoring API usage.

Designed with scalability, clean architecture, and containerized infrastructure in mind.

---

## 🏗️ Architecture

| Layer        | Technology |
|-------------|------------|
| Backend     | Go (Gin Framework) |
| ORM         | GORM |
| Database    | PostgreSQL |
| Cache       | Redis |
| Frontend    | Next.js (App Router) |
| Styling     | TailwindCSS |
| Charts      | Chart.js |
| Auth        | JWT |
| DevOps      | Docker & Docker Compose |

---

## ✨ Core Features

- 🔐 JWT Authentication (Register / Login)
- 👤 Role-Based Access Control (ADMIN / USER)
- 🔑 Secure API Key Generation & Management
- 📊 Real-Time Usage Analytics Dashboard
- 🚦 Configurable Rate Limiting per API Key
- 🗄️ Relational Data Modeling with PostgreSQL
- ⚡ Redis Caching for High Performance
- 🐳 Fully Containerized Development Environment

---

## 🧠 Design Principles

- Clean Architecture (Handler → Service → Repository)
- Clear Separation of Concerns
- Environment-Driven Configuration
- Modular & Scalable Codebase
- Production-Oriented Folder Structure

---

## 📂 Project Structure

```bash
apisentry/
│
├── backend/
│   ├── cmd/
│   │   └── server/              # Application entry point
│   │
│   ├── internal/
│   │   ├── handlers/            # HTTP handlers (controllers)
│   │   ├── services/            # Business logic layer
│   │   ├── repository/          # Database interaction layer
│   │   ├── middleware/          # Auth, RBAC, rate limit middleware
│   │   ├── models/              # Database models
│   │   ├── database/            # DB connection & setup
│   │   └── config/              # Environment configuration
│
├── apisentry-frontend/
│   ├── app/                     # Next.js App Router
│   ├── components/              # Reusable UI components
│   ├── lib/                     # Utility functions & API clients
│   └── types/                   # TypeScript types
│
├── docker-compose.yml           # Multi-container orchestration
└── README.md
```

---

## ⚙️ Local Development Setup

### 1️⃣ Clone Repository

```bash
git clone https://github.com/amareshwar3/apisentry.git
cd apisentry
```

---

### 2️⃣ Start Full Stack with Docker

```bash
docker compose up --build
```

---

### 🖥️ Running Services

| Service      | URL / Port |
|-------------|------------|
| Frontend     | http://localhost:3000 |
| Backend      | http://localhost:8080 |
| PostgreSQL   | localhost:5432 |
| Redis        | localhost:6379 |

---

## 🔐 Authentication Flow

1. Register a new user
2. Login to receive JWT token
3. Include token in header:
   ```
   Authorization: Bearer <your_token>
   ```
4. Access protected routes based on role

---

## 📊 System Capabilities

- API usage tracking
- Role-based route protection
- Rate limiting per API key
- Redis-backed performance optimization
- Clean service-repository architecture

---

## 🚀 Future Enhancements

- Refresh Token Implementation
- Distributed Rate Limiting
- GitHub Actions CI/CD
- Production NGINX Reverse Proxy
- Kubernetes Deployment
- Prometheus + Grafana Monitoring
- Multi-Tenant Support

---

## 🐳 Containerized Infrastructure

API Sentry uses Docker Compose to orchestrate:

- Backend Service
- Frontend Service
- PostgreSQL Database
- Redis Cache

Ensuring reproducible and isolated development environments.

---

## 📈 About Project

- Backend written in Go for performance
- Clean layered architecture
- Real-world API management features
- Infrastructure-ready (Docker-based)
- Easily extendable for enterprise use cases

---
