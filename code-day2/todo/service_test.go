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