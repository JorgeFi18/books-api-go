# 📚 Books API (Go + SQLite)

A robust and simple RESTful API built with **Go (Golang)** and **SQLite**. This project demonstrates a clean layered architecture (Hexagonal/Clean Architecture style) separating concerns between Transport, Service, and Storage layers.

## 🚀 Features

* **CRUD Operations:** Create, Read, Update, and Delete books.
* **Clean Architecture:** Clear separation of concerns.
* **SQLite:** Lightweight, serverless database persistence.
* **Dependency Injection:** Modular design for better testability.

## 🛠️ Architecture

The application follows a unidirectional data flow:

```mermaid
graph LR
    Client[Client / HTTP] -- Request --> Handler[Transport Layer]
    subgraph Core Logic
    Handler -- Validate & Process --> Service[Service Layer]
    end
    subgraph Data Access
    Service -- Query/Exec --> Store[Store Layer]
    Store -- SQL --> DB[(SQLite DB)]
    end
    DB -- Result --> Store
    Store -- Model --> Service
    Service -- Model --> Handler
    Handler -- JSON Response --> Client
    
    style Client fill:#f9f,stroke:#333,stroke-width:2px
    style DB fill:#bbf,stroke:#333,stroke-width:2px
```

## 📂 Project Structure

```text
.
├── internal/
│   ├── model/       # Data structures (Structs)
│   ├── store/       # Database logic (SQL queries)
│   ├── service/     # Business logic & validation
│   └── transport/   # HTTP Handlers (Requests/Responses)
├── main.go          # Entry point & wiring
├── go.mod           # Dependencies
├── requests.http    # VS Code REST Client tests
└── books.db         # Generated automatically
```

## ⚙️ Prerequisites

* **Go 1.22+**
* **GCC Compiler** (Required for `go-sqlite3` CGO driver).
    * *Windows:* Install MinGW or TDM-GCC.
    * *Linux/Mac:* Usually installed by default (`build-essential`).

## ⚡ Getting Started

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/JorgeFi18/books-api-go.git
    cd books-api-go
    ```

2.  **Install dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Run the application:**
    ```bash
    go run main.go
    ```
    You should see:
    > 🚀 Server listen in http://localhost:8080

## 📡 API Endpoints

| Method | Endpoint | Description | Payload Example |
| :--- | :--- | :--- | :--- |
| `GET` | `/books` | Get all books | N/A |
| `GET` | `/books/{id}` | Get book by ID | N/A |
| `POST` | `/books` | Create a new book | `{"title": "Go 101", "author": "Tapir"}` |
| `PUT` | `/books/{id}` | Update a book | `{"title": "Go 102", "author": "Tapir"}` |
| `DELETE` | `/books/{id}` | Delete a book | N/A |

## 🧪 Testing

This project includes a **`requests.http`** file.

If you are using **VS Code** or **Cursor**, install the [REST Client](https://marketplace.visualstudio.com/items?itemName=humao.rest-client) extension. You can then trigger API requests directly from the IDE by clicking the "Send Request" button inside the file.