package task

import "errors"

var (
	// ErrPoolStopped 池已关闭，不再接受新任务。
	ErrPoolStopped = errors.New("task pool is stopped")
	// ErrQueueFull 队列已满，建议前端稍后重试或扩容 worker。
	ErrQueueFull = errors.New("task queue is full")
)
