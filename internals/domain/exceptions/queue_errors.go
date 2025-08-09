package exceptions

import "errors"

var (
	ErrQueueAlreadyExists = errors.New("queue already exists")
)
