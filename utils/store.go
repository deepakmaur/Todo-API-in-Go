package utils

import (
	"lifecycle/models"
	"sync"
)

type Store struct {
	mu     sync.Mutex
	todos  map[int]models.Todo
	nextID int
}

func NewStore() *Store {
	return &Store{
		todos:  make(map[int]models.Todo),
		nextID: 1,
	}
}

func (s *Store) AddTodo(todo models.Todo) models.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	todo.ID = s.nextID
	s.todos[s.nextID] = todo
	s.nextID++
	return todo
}

func (s *Store) DeleteTodo(id int) (models.Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, exist := s.todos[id]
	if !exist {
		return models.Todo{}, false
	}

	delete(s.todos, id)
	return todo, true
}

func (s *Store) UpdateTodo(id int, updated models.Todo) (models.Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	todo, exists := s.todos[id]

	if !exists {
		return models.Todo{}, false
	}

	todo.Title = updated.Title
	todo.Done = updated.Done

	s.todos[id] = todo

	return todo, true

}

func (s *Store) GetTodos() []models.Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todos := make([]models.Todo, 0, len(s.todos))

	for _, t := range s.todos {
		todos = append(todos, t)
	}

	return todos
}
