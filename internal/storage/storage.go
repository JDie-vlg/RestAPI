package storage

import "RestAPI/internal/models"

type Storage interface {
	List() ([]models.Task, error)
	Create(models.Task) (models.Task, error)
	Get(id int) (models.Task, bool)
	Update(id int, task models.Task) (models.Task, error)
	Delete(id int) error
}
