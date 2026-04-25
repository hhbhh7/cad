// Package task 提供异步任务池，用于解耦耗时操作（如算法推理）与 HTTP 请求生命周期。
//
// 设计目标：
//  1. 非阻塞提交：HTTP handler 立即返回 task_id，前端轮询状态
//  2. 并发控制：限制同时在飞的算法请求数量，避免打爆 Python 服务
//  3. 优雅关机：服务退出前等待在飞任务完成，拒绝新任务
//  4. 可观测性：暴露队列深度、成功率、平均耗时等指标
package task

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// Task 任意可执行任务的抽象。由具体业务实现（如 PredictTask）。
type Task interface {
	// ID 任务唯一标识（业务层可用 screening_id 等）
	ID() string
	// Run 执行任务。ctx 由池注入，支持超时与取消。
	Run(ctx context.Context) error
}

// Status 任务运行状态。
type Status int

const (
	StatusQueued    Status = iota // 已入队，等待 Worker 拉取
	StatusRunning                 // 正在执行
	StatusSucceeded               // 成功完成
	StatusFailed                  // 执行失败
)

func (s Status) String() string {
	switch s {
	case StatusQueued:
		return "queued"
	case StatusRunning:
		return "running"
	case StatusSucceeded:
		return "succeeded"
	case StatusFailed:
		return "failed"
	}
	return "unknown"
}

// taskInfo Pool 内部跟踪的任务元数据。
type taskInfo struct {
	ID         string
	Status     Status
	EnqueuedAt time.Time
	StartedAt  time.Time
	FinishedAt time.Time
	Err        string
}

// Pool 固定大小的 worker 池。
//
// 类比 Go 标准库 http.Server：Pool 生命周期 ≈ 程序生命周期，
// 通过 Start() 启动 workers，Shutdown() 优雅关机。
type Pool struct {
	workers   int
	queue     chan Task
	taskCtx   time.Duration // 单任务超时
	wg        sync.WaitGroup
	cancelCtx context.Context
	cancel    context.CancelFunc

	// 统计指标（无锁原子操作）
	submitted atomic.Int64
	succeeded atomic.Int64
	failed    atomic.Int64
	inflight  atomic.Int64

	// 任务信息表（用于查询状态）
	mu    sync.RWMutex
	infos map[string]*taskInfo

	stopped atomic.Bool
}

// Options Pool 构造参数。
type Options struct {
	Workers     int           // 并发 worker 数
	QueueSize   int           // 队列缓冲区大小
	TaskTimeout time.Duration // 单任务超时；<=0 表示不超时
}

// NewPool 构造任务池。调用 Start() 后才开始消费任务。
func NewPool(opt Options) *Pool {
	if opt.Workers <= 0 {
		opt.Workers = 4
	}
	if opt.QueueSize <= 0 {
		opt.QueueSize = 128
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{
		workers:   opt.Workers,
		queue:     make(chan Task, opt.QueueSize),
		taskCtx:   opt.TaskTimeout,
		cancelCtx: ctx,
		cancel:    cancel,
		infos:     make(map[string]*taskInfo),
	}
}

// Start 启动 N 个 worker goroutine。
func (p *Pool) Start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
	log.Printf("[task-pool] 启动完成: workers=%d queue_cap=%d timeout=%s",
		p.workers, cap(p.queue), p.taskCtx)
}

// Submit 非阻塞提交任务。若池已关闭或队列满，返回 error。
func (p *Pool) Submit(t Task) error {
	if p.stopped.Load() {
		return ErrPoolStopped
	}
	info := &taskInfo{
		ID:         t.ID(),
		Status:     StatusQueued,
		EnqueuedAt: time.Now(),
	}
	p.mu.Lock()
	p.infos[t.ID()] = info
	p.mu.Unlock()

	select {
	case p.queue <- t:
		p.submitted.Add(1)
		return nil
	default:
		// 队列满：记录失败，返回明确错误
		p.mu.Lock()
		info.Status = StatusFailed
		info.Err = "queue full"
		info.FinishedAt = time.Now()
		p.mu.Unlock()
		return ErrQueueFull
	}
}

// worker 从队列读取任务并执行。
func (p *Pool) worker(idx int) {
	defer p.wg.Done()
	for {
		select {
		case <-p.cancelCtx.Done():
			return
		case t, ok := <-p.queue:
			if !ok {
				return
			}
			p.execute(idx, t)
		}
	}
}

func (p *Pool) execute(workerIdx int, t Task) {
	p.inflight.Add(1)
	defer p.inflight.Add(-1)

	// 更新状态: running
	p.mu.Lock()
	info := p.infos[t.ID()]
	if info != nil {
		info.Status = StatusRunning
		info.StartedAt = time.Now()
	}
	p.mu.Unlock()

	// 构建带超时的上下文
	ctx := p.cancelCtx
	var cancel context.CancelFunc
	if p.taskCtx > 0 {
		ctx, cancel = context.WithTimeout(ctx, p.taskCtx)
		defer cancel()
	}

	log.Printf("[task-pool] worker=%d 执行任务 id=%s", workerIdx, t.ID())
	err := t.Run(ctx)

	p.mu.Lock()
	if info != nil {
		info.FinishedAt = time.Now()
		if err != nil {
			info.Status = StatusFailed
			info.Err = err.Error()
		} else {
			info.Status = StatusSucceeded
		}
	}
	p.mu.Unlock()

	if err != nil {
		p.failed.Add(1)
		log.Printf("[task-pool] worker=%d 任务失败 id=%s err=%v", workerIdx, t.ID(), err)
	} else {
		p.succeeded.Add(1)
	}
}

// QueryStatus 按任务 ID 查询状态（内存级，不持久化）。
func (p *Pool) QueryStatus(id string) (Status, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if info, ok := p.infos[id]; ok {
		return info.Status, true
	}
	return StatusQueued, false
}

// Stats 快照当前池的运行指标。
type Stats struct {
	Workers    int   `json:"workers"`
	QueueLen   int   `json:"queue_len"`
	QueueCap   int   `json:"queue_cap"`
	Inflight   int64 `json:"inflight"`
	Submitted  int64 `json:"submitted"`
	Succeeded  int64 `json:"succeeded"`
	Failed     int64 `json:"failed"`
}

func (p *Pool) Stats() Stats {
	return Stats{
		Workers:   p.workers,
		QueueLen:  len(p.queue),
		QueueCap:  cap(p.queue),
		Inflight:  p.inflight.Load(),
		Submitted: p.submitted.Load(),
		Succeeded: p.succeeded.Load(),
		Failed:    p.failed.Load(),
	}
}

// Shutdown 优雅关闭：停止接受新任务，等待在飞任务完成或超时。
// 类比 http.Server.Shutdown，不会中断当前运行的任务。
func (p *Pool) Shutdown(ctx context.Context) error {
	if !p.stopped.CompareAndSwap(false, true) {
		return nil // 重复调用直接返回
	}
	close(p.queue)

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Printf("[task-pool] 所有 worker 已退出")
		return nil
	case <-ctx.Done():
		// 超时：强制取消 worker 持有的 ctx
		p.cancel()
		log.Printf("[task-pool] 关闭超时，强制取消剩余任务")
		return ctx.Err()
	}
}
