# Books API

A simple RESTful API for managing books, built with Go.

## Features

- Add, update, delete, and retrieve books
- RESTful endpoints
- JSON request and response bodies
- Designed for easy extension

## Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) 1.18 or later installed

### Installation

1. Clone the repository:

   ```sh
   git clone https://github.com/andresvp17/books-api.git
   cd books-api
   ```

2. Download dependencies:

   ```sh
   go mod tidy
   ```

3. Run the application:

   ```sh
   go run main.go
   ```

   By default, the server will start on port `8080`.

### Example Usage

```
GET    /books           # List all books
GET    /books/{id}      # Get a single book by ID
POST   /books           # Add a new book
PUT    /books/{id}      # Update a book
DELETE /books/{id}      # Delete a book
```

#### Example POST /books

```json
{
  "title": "The Lord of the Rings",
  "author": "J.R.R. Tolkien",
  "published_year": 1954
}
```

#### Example Response

```json
{
  "id": 1,
  "title": "The Lord of the Rings",
  "author": "J.R.R. Tolkien",
  "published_year": 1954
}
```

## Project Structure

```
.
├── main.go
├── handlers/
├── models/
└── ...
```

- **main.go** – app entrypoint (HTTP server setup)
- **handlers/** – HTTP endpoint handlers
- **models/** – business logic and data structures

## Contributing


