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
