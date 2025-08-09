package entities

type Queue struct {
	ID   string
	Name string
}

func NewQueue(id string, name string) *Queue {
	return &Queue{
		ID:   id,
		Name: name,
	}
}
