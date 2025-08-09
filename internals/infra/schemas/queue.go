package schemas

import "queue-service/internals/domain/entities"

type Queue struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (q *Queue) ToEntity() *entities.Queue {
	return entities.NewQueue(q.ID, q.Name)
}
