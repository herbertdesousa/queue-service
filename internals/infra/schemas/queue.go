package schemas

type QueuesSchema struct {
	Queues []QueueSchema `json:"queues"`
}

type QueueSchema struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
