package todo

import "context"

type Storage interface {
    Save(ctx context.Context, t Todo) (Todo, error)
    List(ctx context.Context) ([]Todo, error)
    MarkDone(ctx context.Context, id int) error
}
