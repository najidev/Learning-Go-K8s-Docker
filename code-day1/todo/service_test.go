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
	todo, _ := svc.Add("Write Test")

	err := svc.MarkDone(todo.ID)
	assert.NoError(t, err)
	assert.True(t, svc.List()[0].Done)
}

func TestMarkDone_NotFound(t *testing.T) {
	svc := NewInMemoryService()
	err := svc.MarkDone(4)
	assert.Error(t, err)
}