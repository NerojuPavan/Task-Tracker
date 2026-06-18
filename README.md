# TaskTracker

A personal task management application for organizing work with subtasks, tags, Kanban boards, analytics, and in-app notifications. Built as a full-stack monorepo with a Go REST API, React + TypeScript frontend, and PostgreSQL — all runnable with a single Docker Compose command.

![Tasks list view](docs/screenshots/tasks-list.png)

---

## Table of Contents

- [Features](#features)
- [Screenshots](#screenshots)
- [Tech Stack](#tech-stack)
- [Architecture](#architecture)
- [Quick Start](#quick-start)
- [Demo Data](#demo-data)
- [Project Structure](#project-structure)
- [API Reference](#api-reference)
- [Local Development](#local-development)
- [Testing](#testing)
- [Environment Variables](#environment-variables)

---

## Features

| Feature | Description |
|---------|-------------|
| **Task CRUD** | Create, read, update, and delete tasks with title, description, status, priority, and due dates |
| **Subtasks** | One level of nesting with progress rollup (e.g. `1/3 subtasks done`) |
| **Tags** | Color-coded labels with many-to-many assignment and filtering |
| **Search & Filters** | Full-text search plus filters for status, priority, due date, and tags |
| **Saved Views** | Persist named filter/sort presets for quick recall |
| **Kanban Board** | Drag-and-drop columns by status (To Do → In Progress → Done → Cancelled) |
| **Analytics Dashboard** | Completion rates, overdue counts, charts by status, priority, and tag |
| **Notifications** | In-app bell with alerts for due today, overdue, and completed subtasks |

---

## Screenshots

All screenshots use seeded demo data. Run `./scripts/seed-demo-data.sh` to reproduce the same UI locally.

### Tasks — List View

Filterable task list with search, status/priority/due date filters, saved views, expandable subtasks, and tag badges.

![Tasks list](docs/screenshots/tasks-list.png)

### Task Detail Panel

Side panel for editing a task, managing subtasks, assigning tags, and viewing activity timestamps.

![Task detail](docs/screenshots/task-detail.png)

### Kanban Board

Drag tasks between columns to update status. Cards show priority, due date, and subtask progress.

![Kanban board](docs/screenshots/board.png)

### Analytics Dashboard

Stat cards for open/overdue/due-soon tasks, plus charts for status distribution, priority breakdown, and completion trends.

![Analytics dashboard](docs/screenshots/analytics.png)

### Tags Manager

Create, edit, and delete color-coded tags. Usage count shows how many tasks use each tag.

![Tags manager](docs/screenshots/tags.png)

### Notifications

In-app notification center with unread badge. Alerts for overdue tasks, due today, and completed subtasks.

![Notifications](docs/screenshots/notifications.png)

---

## Tech Stack

| Layer | Technologies |
|-------|-------------|
| **Backend** | Go 1.25, chi router, pgx, golang-migrate |
| **Frontend** | React 19, TypeScript, Vite, TanStack Query, Tailwind CSS, Recharts, dnd-kit |
| **Database** | PostgreSQL 16 |
| **Infrastructure** | Docker Compose |

---

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│  Browser  →  React SPA (localhost:5173)                 │
│              TanStack Query  →  REST JSON /api/v1       │
└────────────────────────────┬────────────────────────────┘
                             │
┌────────────────────────────▼────────────────────────────┐
│  Go API Server (localhost:8080)                         │
│  ┌──────────┐  ┌───────────┐  ┌────────────────────┐  │
│  │ api/     │→ │ service/  │→ │ repository/        │  │
│  │ handlers │  │ business  │  │ SQL (pgx)          │  │
│  └──────────┘  └───────────┘  └─────────┬──────────┘  │
│  ┌──────────────────────────────────────┐│            │
│  │ notifier/ (background scheduler)     ││            │
│  └──────────────────────────────────────┘│            │
└──────────────────────────────────────────┼────────────┘
                                           │
                              ┌────────────▼────────────┐
                              │  PostgreSQL 16          │
                              └─────────────────────────┘
```

**Backend layout** (split by domain for readability):

```
backend/internal/
├── api/           # HTTP handlers + server.go (routes)
├── service/       # Business logic (task, tag, analytics, …)
├── repository/    # Database queries (task, tag, analytics, …)
├── models/        # Shared types
└── notifier/      # Background notification worker
```

---

## Quick Start

**Prerequisites:** Docker and Docker Compose

```bash
git clone <repo-url>
cd TaskTracker
docker compose up --build
```

| Service | URL |
|---------|-----|
| Frontend | http://localhost:5173 |
| API | http://localhost:8080/api/v1 |
| Health check | http://localhost:8080/health |

Optional — load demo data for a populated UI:

```bash
./scripts/seed-demo-data.sh
```

---

## Demo Data

The seed script creates realistic sample data for demos and screenshots:

- **4 tags** — Work, Personal, Urgent, Learning
- **7 tasks** — across all statuses and priorities
- **6 subtasks** — nested under parent tasks
- **2 saved views** — Overdue, In Progress
- **4 notifications** — mix of read and unread

```bash
./scripts/seed-demo-data.sh
```

Regenerate UI screenshots (requires the app running and Playwright):

```bash
./scripts/seed-demo-data.sh
cd frontend && npm run screenshots
```

---

## Project Structure

```
TaskTracker/
├── docker-compose.yml
├── README.md
├── docs/
│   └── screenshots/          # UI screenshots for documentation
├── scripts/
│   ├── seed-demo-data.sh       # Populate demo data via API
│   └── test-api.sh             # Backend API test suite
├── backend/
│   ├── cmd/
│   │   ├── server/             # API entrypoint
│   │   └── migrate/            # Database migrations
│   ├── internal/
│   │   ├── api/                # HTTP layer
│   │   ├── service/            # Business logic
│   │   ├── repository/         # Data access
│   │   ├── models/             # Domain types
│   │   └── notifier/           # Notification scheduler
│   └── migrations/             # SQL schema
└── frontend/
    ├── src/
    │   ├── api/                # Typed API client
    │   ├── components/         # UI components
    │   ├── pages/              # Route pages
    │   ├── hooks/              # TanStack Query hooks
    │   └── types/              # TypeScript types
    └── scripts/
        └── capture-screenshots.mjs
```

---

## API Reference

Base path: `/api/v1`

### Tasks

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/tasks` | List tasks (`?status`, `?priority`, `?tag`, `?q`, `?due`, `?sort`, `?parent`) |
| `POST` | `/tasks` | Create task or subtask |
| `GET` | `/tasks/:id` | Get task with subtasks and tags |
| `PATCH` | `/tasks/:id` | Update task fields |
| `DELETE` | `/tasks/:id` | Delete task (cascades subtasks) |
| `PATCH` | `/tasks/:id/reorder` | Update status/position (Kanban drag) |

### Tags

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/tags` | List all tags with usage count |
| `POST` | `/tags` | Create tag |
| `PATCH` | `/tags/:id` | Update tag |
| `DELETE` | `/tags/:id` | Delete tag |

### Analytics

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/analytics/summary?period=30d` | Dashboard metrics (7d, 30d, 90d) |

### Notifications

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/notifications` | List notifications (`?unread=true`) |
| `GET` | `/notifications/unread-count` | Unread count |
| `PATCH` | `/notifications/:id/read` | Mark one as read |
| `POST` | `/notifications/read-all` | Mark all as read |

### Saved Views

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/views` | List saved views |
| `POST` | `/views` | Create saved view |
| `PATCH` | `/views/:id` | Update saved view |
| `DELETE` | `/views/:id` | Delete saved view |

**Response format:**

```json
{ "data": { ... } }
```

**Error format:**

```json
{ "error": { "message": "...", "status": 400 } }
```

---

## Local Development

Without Docker:

### Prerequisites

- Go 1.25+
- Node.js 20+
- PostgreSQL 16

### Database

```bash
createdb tasktracker
export DATABASE_URL="postgres://tasktracker:secret@localhost:5432/tasktracker?sslmode=disable"
```

### Backend

```bash
cd backend
go run ./cmd/migrate
go run ./cmd/server
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

The Vite dev server proxies `/api` to the backend. Set `VITE_API_URL=/api/v1` (default) or point directly at `http://localhost:8080/api/v1`.

---

## Testing

**Backend API suite** (23 endpoints):

```bash
./scripts/test-api.sh
```

**Frontend integration tests** (via Vite proxy):

```bash
node frontend/scripts/test-frontend-api.mjs
```

**Direct backend tests:**

```bash
API_BASE=http://localhost:8080/api/v1 node frontend/scripts/test-frontend-api.mjs
```

---

## Environment Variables

| Variable | Service | Default | Description |
|----------|---------|---------|-------------|
| `DATABASE_URL` | backend | `postgres://tasktracker:secret@db:5432/tasktracker?sslmode=disable` | PostgreSQL connection string |
| `PORT` | backend | `8080` | API listen port |
| `CORS_ORIGIN` | backend | `http://localhost:5173` | Allowed frontend origin |
| `NOTIFICATION_INTERVAL` | backend | `10m` | Background notification check interval |
| `VITE_API_URL` | frontend | `/api/v1` | API base URL for the React client |

---

## License

MIT
