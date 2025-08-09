package dtos

type CreateQueueRequest struct {
	QueueName string `json:"queueName" validate:"required,min=3,max=255"`
}
