package service

import (
	"context"
	"sync"

	todo "github.com/prince-giri/serverless-twirp-todo/proto_generated"
)

type TodoService struct {
	mu    sync.Mutex
	todos []*todo.Todo
	idSeq int64
}

// CreateTodo adds a new todo item
func (s *TodoService) CreateTodo(ctx context.Context, req *todo.CreateTodoRequest) (*todo.CreateTodoResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.idSeq++
	newTodo := &todo.Todo{
		Id:          s.idSeq,
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
	}
	s.todos = append(s.todos, newTodo)
	return &todo.CreateTodoResponse{Todo: newTodo}, nil
}

// ListTodos returns all todos
func (s *TodoService) ListTodos(ctx context.Context, _ *todo.ListTodosRequest) (*todo.ListTodosResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return &todo.ListTodosResponse{Todos: s.todos}, nil
}
