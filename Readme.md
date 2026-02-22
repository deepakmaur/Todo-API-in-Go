
# **Todo API in Go – Concurrency & Context Safe**

## **Project Overview**

This is a **Todo REST API** built in **Go**, designed to demonstrate **concurrent request handling** and **safe shared state management** using **mutexes** and **context-aware HTTP handlers**.

The API can safely handle **hundreds to thousands of simultaneous requests**, ensuring data consistency and graceful request cancellation.

---

## **Key Features**

* **Concurrency-Safe CRUD**:

  * Multiple clients can create, update, delete, or read todos concurrently.
  * Uses `sync.Mutex` to protect shared in-memory store from race conditions.

* **Automatic Goroutines for Requests**:

  * Go’s HTTP server automatically runs each incoming request in its **own goroutine**.
  * No need to manually create goroutines — your handlers run concurrently by default.

* **Context-Aware Requests**:

  * Uses `r.Context()` to detect if a client disconnects.
  * Long-running requests are canceled automatically to prevent wasted computation and memory leaks.

* **JSON Responses**:

  * Consistent success and error responses in JSON.
  * Efficient streaming of JSON using `json.NewEncoder(w).Encode()`.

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

* All write operations (`AddTodo`, `UpdateTodo`, `DeleteTodo`) are **locked using a mutex**.
* Prevents **race conditions** when multiple requests hit the store simultaneously.

2. **Automatic Concurrency via HTTP Server**

* Go automatically handles **each HTTP request in a separate goroutine**.
* Example: 1000+ users hitting `/todos` → handled efficiently without creating 1000 OS threads.

3. **Context Cancellation**

```go
select {
case <-time.After(2 * time.Second):
    // process request
case <-r.Context().Done():
    utils.Error(w, "Client Disconnected", http.StatusGatewayTimeout)
}
```

* Ensures requests **stop immediately** if the client disconnects, preventing unnecessary work and memory usage.

---

## **Project Structure**

```text
.
├── main.go              # Starts server, defines routes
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

## **What This Project Can Handle**

* **Concurrent users** performing CRUD operations without race conditions.
* **Automatic goroutine concurrency** via Go HTTP server.
* **Safe shared state** using `sync.Mutex`.
* **Request cancellation** using `r.Context()` to prevent wasted work.
* Efficient memory usage and no server crashes under load.

---





