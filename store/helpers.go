package store

import (
	"fmt"
	"strings"
)

func (s *Store) GetAllTodo() []TodoRes {
	todos := []TodoRes{}

	for todoKey := range s.db {
		todoVal := s.db[todoKey]
		todos = append(todos, TodoRes{
			ID:          todoKey,
			Title:       todoVal.Title,
			Description: todoVal.Description,
		})
	}

	return todos
}

func (s *Store) CreateTodo(todo Todo) {
	l := len(s.db)
	s.db[l+1] = todo
}

func (s *Store) DeleteTodo(key int) {
	delete(s.db, key)
}

func (s *Store) Update(key int, title, desc string) error {
	_, ok := s.db[key]
	if !ok {
		return fmt.Errorf("could not find todo with key: %v", key)
	}

	newTodo := s.db[key]
	if strings.TrimSpace(desc) != "" {
		newTodo.Description = desc
	}
	if strings.TrimSpace(title) != "" {
		newTodo.Title = title
	}

	s.db[key] = newTodo

	return nil
}
