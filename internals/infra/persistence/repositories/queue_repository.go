package repositories

import "queue-service/internals/domain/entities"

type QueueRepository struct {
}

func NewQueueRepository() *QueueRepository {
	return &QueueRepository{}
}

func (r *QueueRepository) FindByName(name string) (entities.Queue, error) {
	return entities.Queue{}, nil
}

func (r *QueueRepository) Create(queue *entities.Queue) error {
	return nil
}
