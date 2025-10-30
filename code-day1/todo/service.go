// Package todo : todo list for my go learning
package todo

import "errors"

type Todo struct {
	ID int
	Title string
	Done bool
}

// Service defines the todo manager interface (small, testable)

type Service interface {
	Add(title string) (Todo, error)
	List() []Todo
	MarkDone(id int) error
}

type InMemoryService struct {
	todos []Todo
	next int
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

	return errors.New("Todo not found")
}