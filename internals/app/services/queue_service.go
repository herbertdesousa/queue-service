package services

import (
	"queue-service/internals/app/dtos"
	"queue-service/internals/domain/entities"
	"queue-service/internals/domain/exceptions"
	"queue-service/internals/infra/persistence/repositories"

	"github.com/google/uuid"
)

type QueueService struct {
	queueRepository *repositories.QueueRepository
}

func NewQueueService(queueRepository *repositories.QueueRepository) *QueueService {
	return &QueueService{
		queueRepository: queueRepository,
	}
}

func (s *QueueService) Create(dto dtos.CreateQueueRequest) error {
	existingQueue, err := s.queueRepository.FindByName(dto.QueueName)

	if err != nil {
		return err
	}

	if existingQueue.ID != "" {
		return exceptions.ErrQueueAlreadyExists
	}

	queue := entities.NewQueue(uuid.New().String(), dto.QueueName)

	return s.queueRepository.Create(queue)
}
