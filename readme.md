# 🖥️ 1337b04rd

1337b04rd is a modern web application built with **Golang**, **PostgreSQL**, **Redis**, and **MinIO**.  
It’s designed to store and retrieve posts, manage user sessions, and handle file uploads — all inside a containerized environment.

---

## 🚀 Features

- 📝 **Post Management** — Create, read, and manage posts easily.
- 📦 **File Uploads** — Store files in MinIO (S3-compatible object storage).
- ⚡ **Caching & Sessions** — Powered by Redis for faster performance.
- 🔄 **Database Storage** — PostgreSQL as the reliable data layer.
- 🐳 **Containerized Setup** — Run the entire stack via Docker Compose.

---

## 🛠 Tech Stack

- **Golang** — Backend logic, API endpoints, and service orchestration.
- **PostgreSQL** — Persistent relational database.
- **Redis** — Session management & caching layer.
- **MinIO** — S3-compatible file storage for uploads.
- **Docker & Docker Compose** — Easy environment setup.

---

## 🗃️ Database & Storage Layout

- **posts** — Stores post content and metadata.
- **users** — User accounts and authentication info.
- **redis** — In-memory cache for sessions & data.
- **minio** — Object storage for uploaded files.

---

## 1️⃣ Clone the Repository

```bash
git clone https://github.com/yourusername/1337b04rd.git
cd 1337b04rd 
```

## 🐳 Getting Started (with Docker)

```bash
docker compose up --build
```
 ## 📂 Project Structure
```bash
 .
├── cmd/                  # Main Go app entry point
├── internal/             # Services, handlers, and business logic
├── docker-compose.yml    # Docker Compose setup
├── Dockerfile            # Build instructions for the Go app
├── .env.example          # Example environment config
└── README.md             # This file
```
