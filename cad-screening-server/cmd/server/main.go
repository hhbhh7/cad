package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cad-screening/internal/audit"
	"cad-screening/internal/config"
	"cad-screening/internal/db"
	"cad-screening/internal/router"
	"cad-screening/internal/seed"
	"cad-screening/internal/task"

	"gorm.io/gorm/logger"
)

func main() {
	cfgFile := flag.String("config", "", "配置文件路径，默认自动查找 ./config.yaml")
	flag.Parse()

	// 1. 加载配置
	cfg, err := config.Load(*cfgFile)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 2. 连接数据库
	logLevel := logger.Info
	if cfg.Server.Mode == "release" {
		logLevel = logger.Warn
	}
	gormDB, err := db.New(&cfg.Database, logLevel)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	sqlDB, _ := gormDB.DB()
	defer sqlDB.Close()
	log.Printf("数据库连接成功: %s:%d/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	if err := seed.EnsureDefaults(gormDB); err != nil {
		log.Printf("初始化种子数据: %v", err)
	}

	// 3. 启动审计服务（异步写 operation_log 表）
	auditSvc := audit.New(gormDB, 1024)
	log.Printf("审计服务已启动 (buffer=1024)")

	// 4. 启动算法异步任务池
	taskPool := task.NewPool(task.Options{
		Workers:     4,                // 同时最多 4 个推理任务
		QueueSize:   64,               // 队列最多缓冲 64 个待执行任务
		TaskTimeout: 5 * time.Minute,  // 单任务超时 5 分钟
	})
	taskPool.Start()

	// 5. 初始化路由
	r := router.Setup(cfg, gormDB, taskPool, auditSvc)

	// 6. 启动 HTTP 服务（支持优雅关机）
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	go func() {
		log.Printf("服务启动，监听端口 %d (mode=%s)", cfg.Server.Port, cfg.Server.Mode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	// 等待 SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("收到退出信号，正在优雅关机...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 优雅关机顺序：HTTP 先停 → 等任务池排空 → 落最后一批审计日志
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP 优雅关机失败: %v", err)
	}
	if err := taskPool.Shutdown(shutdownCtx); err != nil {
		log.Printf("任务池关机超时: %v", err)
	}
	if err := auditSvc.Shutdown(shutdownCtx); err != nil {
		log.Printf("审计服务关机超时: %v", err)
	}
	log.Println("服务已安全退出")
}
