// Package todo : todo list for my go learning
package todo

import "context"

type Todo struct {
    ID    int
    Title string
    Done  bool
}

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
