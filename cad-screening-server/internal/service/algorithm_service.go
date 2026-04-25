package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type AlgorithmService struct {
	BaseURL    string
	HTTPClient *http.Client
}

type AlgorithmRequest struct {
	PatientID     string                 `json:"patient_id"`
	ScreeningID   string                 `json:"screening_id"`
	ClinicalData  map[string]interface{} `json:"clinical_data"`
	RetinalImages map[string]interface{} `json:"retinal_images"`
	ModelVersion  string                 `json:"model_version"`
}

type AlgorithmResponse struct {
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Data    *AlgorithmResult `json:"data"`
}

type AlgorithmResult struct {
	CADProbability   float64                `json:"cad_probability"`
	CADResult        int                    `json:"cad_result"`
	RiskLevel        int                    `json:"risk_level"`
	Confidence       float64                `json:"confidence"`
	ModelVersion     string                 `json:"model_version"`
	ProcessingTimeMs int                    `json:"processing_time_ms"`
	AttentionMapURL  string                 `json:"attention_map_url"`
	Detail           map[string]interface{} `json:"detail"`
}

func NewAlgorithmService(baseURL string) *AlgorithmService {
	return &AlgorithmService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 5 * time.Minute,
		},
	}
}

func (s *AlgorithmService) Predict(ctx context.Context, req *AlgorithmRequest) (*AlgorithmResult, error) {
	if s.BaseURL == "" {
		return nil, fmt.Errorf("algorithm.base_url 未配置")
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	url := s.BaseURL + "/api/v1/cad/predict"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := s.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	var algo AlgorithmResponse
	if err := json.Unmarshal(respBody, &algo); err != nil {
		return nil, fmt.Errorf("解析算法响应失败: %w, body=%s", err, string(respBody))
	}
	if algo.Code != 0 {
		return nil, fmt.Errorf("算法错误: %s", algo.Message)
	}
	if algo.Data == nil {
		return nil, fmt.Errorf("算法返回 data 为空")
	}
	return algo.Data, nil
}
