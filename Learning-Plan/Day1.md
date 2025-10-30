# 📅 Day 1: Idiomatic Go Foundations

## 📖 Step 1: Learn Idiomatic Go

- [Effective Go](https://go.dev/doc/effective_go) → focus on naming, error handling, interfaces.  
- [Uber Go Style Guide](https://github.com/uber-go/guide) → best practices in real projects.  
- [Dave Cheney’s Practical Go](https://dave.cheney.net/practical-go) → slides worth skimming.  
- [Day 1 - Full Code](../code-day1/)

👉 **Key things to pay attention to:**  
- Prefer small interfaces (`io.Reader` style).  
- Return error as the last value `(val, err)`.  
- Use struct embedding wisely.  
- Keep functions small and focused.  
- Don’t repeat yourself → favor reusability.  

---

## 🛠 Step 2: Setup Tools

Install the stack:  
```bash
go install github.com/stretchr/testify@latest
go install github.com/vektra/mockery/v2@latest
```
or 

```bash
go get github.com/stretchr/testify
go get github.com/vektra/mockery/v2
go mod tidy
```
Check:
```bash
go test ./...
mockery --version
```

## 📦 Step 3: Small Project – “Todo Service”

We’ll build a Todo Manager with idiomatic Go and tests.

### 1. Project structure
```bash
go mod init todoproject
mkdir -p todo
```
```go
todo-service/
 ├── todo/
 │    ├── service.go
 │    └── service_test.go
 └── go.mod
```

### 2. Core Service (`todo/service.go`)
```go
package todo

import "errors"

type Todo struct {
	ID    int
	Title string
	Done  bool
}

// Service defines the todo manager interface (small, testable).
type Service interface {
	Add(title string) (Todo, error)
	List() []Todo
	MarkDone(id int) error
}

type InMemoryService struct {
	todos []Todo
	next  int
}

func NewInMemoryService() *InMemoryService {
	return &InMemoryService{next: 1}
}

func (s *InMemoryService) Add(title string) (Todo, error) {
	if title == "" {
		return Todo{}, errors.New("title cannot be empty")
	}
	t := Todo{ID: s.next, Title: title}
	s.next++
	s.todos = append(s.todos, t)
	return t, nil
}

func (s *InMemoryService) List() []Todo {
	return s.todos
}

func (s *InMemoryService) MarkDone(id int) error {
	for i := range s.todos {
		if s.todos[i].ID == id {
			s.todos[i].Done = true
			return nil
		}
	}
	return errors.New("todo not found")
}
```

### 3. Unit Tests (`todo/service_test.go`)

```go
package todo

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddTodo(t *testing.T) {
	svc := NewInMemoryService()

	todo, err := svc.Add("Learn Go")
	assert.NoError(t, err)
	assert.Equal(t, 1, todo.ID)
	assert.Equal(t, "Learn Go", todo.Title)

	todos := svc.List()
	assert.Len(t, todos, 1)
}

func TestAddEmptyTitle(t *testing.T) {
	svc := NewInMemoryService()
	_, err := svc.Add("")
	assert.Error(t, err)
}

func TestMarkDone(t *testing.T) {
	svc := NewInMemoryService()
	todo, _ := svc.Add("Write tests")

	err := svc.MarkDone(todo.ID)
	assert.NoError(t, err)

	assert.True(t, svc.List()[0].Done)
}

func TestMarkDone_NotFound(t *testing.T) {
	svc := NewInMemoryService()
	err := svc.MarkDone(42)
	assert.Error(t, err)
}
```

Run tests:
```bash
go test ./todo -v
```

### 4. (Optional) Generate Mock with Mockery

```bash
mockery --dir=todo --name=Service --output=mocks --case=underscore
```
🔍 Why?

- `--dir=todo` → tells mockery to look into todo/ where the interface lives.
- `--name=Service` → the interface name.
- `--output=mocks` → puts the generated mock in mocks/.