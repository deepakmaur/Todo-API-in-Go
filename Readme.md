
# **Todo API in Go – Concurrency & Context Safe**

## **Project Overview**

This is a **Todo REST API** built in **Go**, demonstrating **safe concurrent request handling** and **shared state management** using **mutexes** and **context-aware HTTP handlers**.

The API can handle **hundreds to thousands of simultaneous requests**, ensuring data consistency and graceful cancellation for disconnected clients.

---

## **Key Features**

* **Concurrency-Safe CRUD**:
  Multiple clients can create, update, delete, or read todos concurrently. `sync.Mutex` protects the in-memory store from race conditions.

* **Automatic Goroutines for Requests**:
  Go’s HTTP server runs each incoming request in its own goroutine automatically, allowing safe parallel request handling without manual thread management.

* **Context-Aware Requests**:
  Uses `r.Context()` to detect client disconnections. Long-running requests are canceled to prevent wasted computation and memory leaks.

* **JSON Responses**:
  Consistent success and error responses in JSON. Efficient streaming using `json.NewEncoder(w).Encode()`.

---

## **Concurrency Handling**

1. **Shared Store Protection**

```go
type Store struct {
    mu     sync.Mutex
    todos  map[int]Todo
    nextID int
}
```

* Write operations (`AddTodo`, `UpdateTodo`, `DeleteTodo`) are **locked using a mutex**, preventing race conditions.

2. **Automatic Concurrency via HTTP Server**

* Each HTTP request runs in its **own goroutine**.
* Handles 100+ to 1000+ simultaneous users efficiently without creating thousands of OS threads.

3. **Context Cancellation**

```go
select {
case <-time.After(2 * time.Second):
    // process request
case <-r.Context().Done():
    utils.Error(w, "Client Disconnected", http.StatusGatewayTimeout)
}
```

* Requests stop immediately if the client disconnects, saving memory and CPU.

---

## **Project Structure**

```text
.
├── main.go              # Starts server and defines routes
├── handlers/            # HTTP request handlers
│   └── handler.go
├── utils/               # Store & JSON helpers
│   ├── store.go
│   └── response.go
├── models/              # Todo struct
│   └── models.go
└── README.md
```

---

## **API Endpoints**

| Method | Endpoint      | Description         |
| ------ | ------------- | ------------------- |
| GET    | `/todos`      | Get all todos       |
| POST   | `/todos`      | Add a new todo      |
| PUT    | `/todos/{id}` | Update a todo by ID |
| DELETE | `/todos/{id}` | Delete a todo by ID |

**Example `POST /todos` payload**:

```json
{
  "title": "Learn Go concurrency",
  "done": false
}
```

---

## **Capabilities**

* Safely handle **100+ to 1000+ concurrent users** performing CRUD operations.
* **Automatic concurrency** via Go HTTP server goroutines.
* **Safe shared state** using `sync.Mutex`.
* **Request cancellation** with `r.Context()` to prevent wasted work and memory leaks.
* Efficient memory usage and high server stability under load.

---


If you want, I can also **write a 3–4 line “Project Summary” for your portfolio/LinkedIn** that condenses all this for quick reading. Do you want me to do that?
