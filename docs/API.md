# Personal Note Taker API

REST API for low-friction task and note capture.

Base URL:

```text
http://localhost:8080
```

---

# Data Model

## Task

```json
{
  "id": "1",
  "content": "Write API documentation",
  "state": "inbox",
  "source": "fedora_shortcut",
  "created_at": "2026-05-29T10:30:00Z",
  "updated_at": null,
  "completed_at": null,
  "deleted_at": null
}
```

### Fields

| Field | Type | Description |
|------|------|------|
| id | string | Auto-generated identifier |
| content | string | Task content |
| state | string | Workflow state |
| source | string/null | Capture source |
| created_at | datetime | Creation timestamp |
| updated_at | datetime/null | Last modification timestamp |
| completed_at | datetime/null | Completion timestamp |
| deleted_at | datetime/null | Soft delete timestamp |

---

# Endpoints

## Create Task

Create a new task.

### Request

`POST /tasks`

Body:

```json
{
  "content": "Buy milk",
  "source": "mobile"
}
```

### Response

`201 Created`

```json
{
  "id": "1",
  "content": "Buy milk",
  "state": "inbox",
  "source": "mobile",
  "created_at": "2026-05-29T10:30:00Z",
  "updated_at": null,
  "completed_at": null,
  "deleted_at": null
}
```

### Example

```bash
curl -X POST localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"content":"Buy milk","source":"mobile"}'
```

---

## List Tasks

Retrieve all tasks.

### Request

`GET /tasks`

### Response

`200 OK`

```json
[
  {
    "id": "1",
    "content": "Buy milk",
    "state": "inbox"
  }
]
```

### Example

```bash
curl localhost:8080/tasks
```

---

## Get Task by ID

Retrieve a single task.

### Request

`GET /tasks/{id}`

### Response

`200 OK`

```json
{
  "id": "1",
  "content": "Buy milk",
  "state": "inbox"
}
```

### Example

```bash
curl localhost:8080/tasks/1
```

### Errors

| Status | Meaning |
|------|------|
| 404 | Task not found |

---

## Update Task

Partially update a task.

### Request

`PATCH /tasks/{id}`

Body (all fields optional):

```json
{
  "state": "completed"
}
```

Possible fields:

```json
{
  "content": "Updated content",
  "state": "completed",
  "source": "web"
}
```

### Response

`200 OK`

```json
{
  "id": "1",
  "content": "Updated content",
  "state": "completed",
  "updated_at": "2026-05-29T12:00:00Z"
}
```

### Example

```bash
curl -X PATCH localhost:8080/tasks/1 \
-H "Content-Type: application/json" \
-d '{"state":"completed"}'
```

### Errors

| Status | Meaning |
|------|------|
| 400 | Invalid payload |
| 404 | Task not found |

---

## Delete Task

Soft delete a task.

### Request

`DELETE /tasks/{id}`

### Response

`200 OK`

```json
{
  "id": "1",
  "deleted_at": "2026-05-29T12:30:00Z"
}
```

### Example

```bash
curl -X DELETE localhost:8080/tasks/1
```

### Notes

This endpoint performs a **soft delete**. Records remain in the database.

### Errors

| Status | Meaning |
|------|------|
| 404 | Task not found |

---

# Error Handling

Standard error format:

```json
{
  "error": "Task not found"
}
```

Common status codes:

| Status | Meaning |
|------|------|
| 200 | Success |
| 201 | Resource created |
| 400 | Invalid request |
| 404 | Resource not found |
| 500 | Internal server error |