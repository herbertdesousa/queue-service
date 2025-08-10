package repositories

import (
	"encoding/json"
	"os"
	"queue-service/internals/domain/entities"
	"queue-service/internals/infra/schemas"
)

type QueueRepository struct {
}

func NewQueueRepository() *QueueRepository {
	return &QueueRepository{}
}

var filePath = "queues.json"

func readQueuesFile() (schemas.QueuesSchema, error) {
	data, err := os.ReadFile(filePath)

	if err != nil {
		file, err := os.Create(filePath)

		if err != nil {
			return schemas.QueuesSchema{}, err
		}

		file.Write([]byte("{\"queues\":[]}"))

		return schemas.QueuesSchema{}, nil
	}

	var queuesSchema schemas.QueuesSchema

	err = json.Unmarshal(data, &queuesSchema)

	if err != nil {
		return schemas.QueuesSchema{}, err
	}

	return queuesSchema, nil
}

func (r *QueueRepository) FindByName(name string) (entities.Queue, error) {
	queues, err := readQueuesFile()

	if err != nil {
		return entities.Queue{}, err
	}

	for _, queue := range queues.Queues {
		if queue.Name == name {
			return entities.NewQueue(queue.ID, queue.Name), nil
		}
	}

	return entities.Queue{}, nil
}

func (r *QueueRepository) Create(queue entities.Queue) error {
	return nil
}
