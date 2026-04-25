package handler

import (
	"cad-screening/internal/pkg/response"
	"cad-screening/internal/task"

	"github.com/gin-gonic/gin"
)

// MetricsHandler 暴露任务池运行指标，方便前端 / Prometheus / 论文截图。
type MetricsHandler struct {
	Pool *task.Pool
}

// TaskStats GET /metrics/tasks
//
// 返回示例：
//
//	{
//	  "workers": 4, "queue_len": 2, "queue_cap": 64,
//	  "inflight": 1, "submitted": 87, "succeeded": 80, "failed": 6
//	}
func (h *MetricsHandler) TaskStats(c *gin.Context) {
	if h.Pool == nil {
		response.OK(c, gin.H{"enabled": false})
		return
	}
	response.OK(c, h.Pool.Stats())
}
