package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"cad-screening/internal/audit"
	"cad-screening/internal/model"

	"gorm.io/gorm"
)

// PredictTask 算法预测任务，实现 task.Task 接口。
//
// 为什么单独成类型：
//  1. Run() 的 ctx 由任务池注入，支持超时 / 优雅关机
//  2. 任务执行与 HTTP 请求完全解耦，方便后续接入消息队列（如 Kafka / Redis Stream）
//  3. 便于单测：Mock algo 即可验证任务编排逻辑
type PredictTask struct {
	ScreeningID   int64
	PatientID     int64
	ClinicalData  map[string]interface{}
	RetinalImages map[string]interface{}
	DB            *gorm.DB
	Algo          *AlgorithmService
	Audit         *audit.Service
}

func (t *PredictTask) ID() string {
	return fmt.Sprintf("predict-%d", t.ScreeningID)
}

func (t *PredictTask) Run(ctx context.Context) error {
	req := &AlgorithmRequest{
		PatientID:     fmt.Sprintf("%d", t.PatientID),
		ScreeningID:   fmt.Sprintf("%d", t.ScreeningID),
		ClinicalData:  t.ClinicalData,
		RetinalImages: t.RetinalImages,
		ModelVersion:  "v1.0-chdnet",
	}
	start := time.Now()
	result, err := t.Algo.Predict(ctx, req)
	if err != nil {
		log.Printf("[predict-task] 算法调用失败 screening=%d: %v", t.ScreeningID, err)
		// 回滚状态为"已完善"，允许用户重试
		_ = t.DB.Model(&model.ScreeningRecord{}).
			Where("id = ?", t.ScreeningID).
			Update("status", StatusDataReady).Error
		t.logAudit("predict_failed", map[string]any{"error": err.Error()})
		return err
	}
	costMs := int(time.Since(start).Milliseconds())

	// 持久化预测结果
	now := time.Now()
	updates := map[string]interface{}{
		"status":              StatusResult,
		"cad_probability":     result.CADProbability,
		"cad_result":          int8(result.CADResult),
		"risk_level":          int8(result.RiskLevel),
		"algorithm_version":   result.ModelVersion,
		"algorithm_called_at": now,
		"algorithm_cost_ms":   costMs,
	}
	if err := t.DB.Model(&model.ScreeningRecord{}).
		Where("id = ?", t.ScreeningID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("持久化结果失败: %w", err)
	}

	// 保存算法原始输出到快照表
	outBytes, _ := json.Marshal(result)
	outStr := string(outBytes)
	_ = t.DB.Model(&model.ScreeningDetailSnapshot{}).
		Where("screening_id = ?", t.ScreeningID).
		Update("algorithm_output", outStr).Error

	log.Printf("[predict-task] screening=%d 完成 prob=%.4f risk=%d cost=%dms",
		t.ScreeningID, result.CADProbability, result.RiskLevel, costMs)

	t.logAudit("predict_succeeded", map[string]any{
		"probability":   result.CADProbability,
		"risk_level":    result.RiskLevel,
		"cost_ms":       costMs,
		"model_version": result.ModelVersion,
	})
	return nil
}

func (t *PredictTask) logAudit(action string, detail any) {
	if t.Audit == nil {
		return
	}
	sid := t.ScreeningID
	t.Audit.Log(&audit.Entry{
		Module:     "screening",
		Action:     action,
		TargetType: "screening",
		TargetID:   &sid,
		Detail:     detail,
	})
}
