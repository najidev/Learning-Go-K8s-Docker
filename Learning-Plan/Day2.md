# Day 2 – Go Patterns + Testing

🎯 **Goal:** Apply idiomatic Go patterns with testability in mind by introducing interfaces, dependency injection, mocks, and Go’s `context`.

## 📚 Resources
- [Practical Go: Real world advice (Dave Cheney)](https://dave.cheney.net/practical-go/presentations/qcon-china.html)
- [Go blog: context](https://go.dev/blog/context)
- [Mockery](https://github.com/vektra/mockery)
- [Day 2 - Full Code](../code-day2/)

## 🛠 Steps
### Step 1 – Refactor Todo app: Extract storage into an interface

#### todo/storage.go
```go
package todo

import "context"

type Storage interface {
    Save(ctx context.Context, t Todo) (Todo, error)
    List(ctx context.Context) ([]Todo, error)
    MarkDone(ctx context.Context, id int) error
}
```

### Step 2 – Implement In-Memory Storage

#### todo/storage_inmemory.go
```go
package todo

import (
    "context"
    "errors"
)

type InMemoryStorage struct {
    todos []Todo
    next  int
}

func NewInMemoryStorage() *InMemoryStorage {
    return &InMemoryStorage{next: 1}
}

func (s *InMemoryStorage) Save(ctx context.Context, t Todo) (Todo, error) {
    if t.Title == "" {
        return Todo{}, errors.New("title cannot be empty")
    }
    t.ID = s.next
    s.next++
    s.todos = append(s.todos, t)
    return t, nil
}

func (s *InMemoryStorage) List(ctx context.Context) ([]Todo, error) {
    return s.todos, nil
}

func (s *InMemoryStorage) MarkDone(ctx context.Context, id int) error {
    for i := range s.todos {
        if s.todos[i].ID == id {
            s.todos[i].Done = true
            return nil
        }
    }
    return errors.New("todo not found")
}

```

### Step 3 – Service Layer with Dependency Injection

#### todo/service.go
```go
package todo

import "context"

type Service struct {
    storage Storage
}

func NewService(storage Storage) *Service {
    return &Service{storage: storage}
}

func (s *Service) Add(ctx context.Context, title string) (Todo, error) {
    return s.storage.Save(ctx, Todo{Title: title})
}

func (s *Service) List(ctx context.Context) ([]Todo, error) {
    return s.storage.List(ctx)
}

func (s *Service) MarkDone(ctx context.Context, id int) error {
    return s.storage.MarkDone(ctx, id)
}

```
This allows us to swap storage backends (in-memory, file, DB) without changing the service.

### Step 4 – Generate a Mock with Mockery
From project root:
```bash
mockery --dir=todo --name=Storage --output=mocks --case=underscore
```
This generates `mocks/storage.go`.

### Step 5 – Write Tests with Testify + Mocks

#### todo/service_test.go

```go
package todo_test

import (
	"context"
	"testing"

	"todoservice/mocks"  // todoserviceis our module name from go.mod
	"todoservice/todo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAddTodo_UsesStorage(t *testing.T) {
    ctx := context.Background()
    mockStorage := new(mocks.Storage)

    expected := todo.Todo{ID: 1, Title: "Learn Go"}
    mockStorage.On("Save", ctx, mock.AnythingOfType("todo.Todo")).
        Return(expected, nil)

    svc := todo.NewService(mockStorage)

    result, err := svc.Add(ctx, "Learn Go")

    assert.NoError(t, err)
    assert.Equal(t, "Learn Go", result.Title)
    mockStorage.AssertExpectations(t)
}
```
Run tests:
```bash
go test ./todo -v
```

Results:

```makefile
=== RUN   TestAddTodo_UsesStorage
--- PASS: TestAddTodo_UsesStorage (0.00s)
PASS
ok      todoservice/todo        0.005s
```

### Step 6 – Explore `context` Package

Create a playground file to experiment:
#### context_demo.go

```go
package main

import (
    "context"
    "fmt"
    "time"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()

    select {
    case <-time.After(5 * time.Second):
        fmt.Println("Finished work")
    case <-ctx.Done():
        fmt.Println("Canceled:", ctx.Err())
    }
}
```

Run it:

```bash
go run context_demo.go
```

Expected output (after ~2s):
```makefile
Canceled: context deadline exceeded
```
---------------------------------------------------
# 💻 Project

Extend the Todo service by:

- Using the Storage interface.
- Implementing In-Memory storage.
- Writing tests using mocks.
---------------------------------------------------

# ⭐ Stretch Goal

- Add a FileStorage implementation that saves todos into a JSON file.
- Swap between InMemoryStorage and FileStorage in main.go.