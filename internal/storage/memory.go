package storage

import (
	"RestAPI/internal/models"
	"errors"
	"sync"
)

type InMemoryStorage struct {
	tasks  map[int]models.Task
	mu     sync.RWMutex
	nextID int
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

func (s *InMemoryStorage) List() ([]models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (s *InMemoryStorage) Create(task models.Task) (models.Task, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = s.nextID
	s.nextID++
	s.tasks[task.ID] = task

	return task, nil
}

func (s *InMemoryStorage) Get(id int) (models.Task, bool) {

	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]

	return task, exists
}

func (s *InMemoryStorage) Update(id int, task models.Task) (models.Task, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return models.Task{}, errors.New("task not found")
	}

	task.ID = id
	s.tasks[id] = task

	return task, nil
}

func (s *InMemoryStorage) Delete(id int) error {

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return errors.New("task not found")
	}

	delete(s.tasks, id)

	return nil
}
