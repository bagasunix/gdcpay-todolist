package asynq

import (
	"context"

	hibiken "github.com/hibiken/asynq"
)

type TaskEntry struct {
	TaskType string
	Queue    string
	Priority int
	Handler  func(context.Context, *hibiken.Task) error
}

func NewServeMux(entries []TaskEntry) *hibiken.ServeMux {
	mux := hibiken.NewServeMux()
	for _, e := range entries {
		mux.HandleFunc(e.TaskType, e.Handler)
	}
	return mux
}

func BuildQueues(entries []TaskEntry) map[string]int {
	queues := make(map[string]int, len(entries))
	for _, e := range entries {
		queues[e.Queue] = e.Priority
	}
	return queues
}
