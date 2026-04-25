// Package audit 异步审计日志：将业务操作落库到 operation_log 表。
//
// 关键点：
//  1. 异步写入：业务 handler 调 Log() 投递到 channel，DB IO 不阻塞请求路径
//  2. 丢弃优先于阻塞：channel 满时丢最老的日志而不是阻塞业务（审计容忍少量丢失）
//  3. 结构化：把 target_type/target_id/detail 抽成强类型，避免字符串拼接
package audit

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"cad-screening/internal/model"

	"gorm.io/gorm"
)

// Entry 审计日志条目（与 model.OperationLog 字段对齐）。
type Entry struct {
	UserID     *int64
	Username   string // 仅用于日志打印，不写表
	Module     string // patient / screening / auth / user
	Action     string // create / update / delete / login / submit / review / reset_password
	TargetType string
	TargetID   *int64
	Detail     any // 任意结构，序列化为 JSON
	IP         string
}

// Service 审计服务：维护一个异步写入 channel。
//
// 类比 Go log 标准库，Service 是单例，整个进程共享一个实例。
type Service struct {
	db     *gorm.DB
	ch     chan *Entry
	wg     sync.WaitGroup
	cancel context.CancelFunc
	closed chan struct{}
}

// New 构造审计服务。buffer<=0 时默认 512。
func New(db *gorm.DB, buffer int) *Service {
	if buffer <= 0 {
		buffer = 512
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{
		db:     db,
		ch:     make(chan *Entry, buffer),
		cancel: cancel,
		closed: make(chan struct{}),
	}
	s.wg.Add(1)
	go s.loop(ctx)
	return s
}

// Log 异步投递一条审计日志。
// channel 满时非阻塞丢弃（审计可容忍少量丢失，不能拖垮主流程）。
func (s *Service) Log(e *Entry) {
	if e == nil {
		return
	}
	select {
	case s.ch <- e:
	default:
		log.Printf("[audit] channel 已满，丢弃日志 module=%s action=%s user=%s",
			e.Module, e.Action, e.Username)
	}
}

// loop 后台写入 goroutine，批量 flush 降低 DB 压力。
func (s *Service) loop(ctx context.Context) {
	defer s.wg.Done()
	defer close(s.closed)

	const batchSize = 32
	const flushInterval = 500 * time.Millisecond

	buf := make([]*Entry, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	flush := func() {
		if len(buf) == 0 {
			return
		}
		logs := make([]model.OperationLog, 0, len(buf))
		for _, e := range buf {
			detailStr := serializeDetail(e.Detail)
			logs = append(logs, model.OperationLog{
				UserID:     e.UserID,
				Module:     strPtr(e.Module),
				Action:     strPtr(e.Action),
				TargetType: strPtr(e.TargetType),
				TargetID:   e.TargetID,
				Detail:     detailStr,
				IP:         strPtr(e.IP),
			})
		}
		if err := s.db.Create(&logs).Error; err != nil {
			log.Printf("[audit] 批量写入失败 count=%d err=%v", len(logs), err)
		}
		buf = buf[:0]
	}

	for {
		select {
		case <-ctx.Done():
			// drain 剩余再退出
			for {
				select {
				case e := <-s.ch:
					buf = append(buf, e)
				default:
					flush()
					return
				}
			}
		case e := <-s.ch:
			buf = append(buf, e)
			if len(buf) >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

// Shutdown 停止接受新日志、等待剩余日志落库。
func (s *Service) Shutdown(ctx context.Context) error {
	s.cancel()
	select {
	case <-s.closed:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func serializeDetail(v any) *string {
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok {
		return &s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	s := string(b)
	return &s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
