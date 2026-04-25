package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"cad-screening/internal/audit"
	"cad-screening/internal/model"
	"cad-screening/internal/task"

	"gorm.io/gorm"
)

const (
	StatusPending    int8 = 0
	StatusDataReady  int8 = 1
	StatusProcessing int8 = 2
	StatusResult     int8 = 3
	StatusReviewed   int8 = 4
	StatusReport     int8 = 5
)

type ScreeningService struct {
	DB            *gorm.DB
	Algo          *AlgorithmService
	PublicBaseURL string // 图像访问前缀
	Pool          *task.Pool
	Audit         *audit.Service
}

type ScreeningDetail struct {
	model.ScreeningRecord
	Patient   *PatientDetail        `json:"patient,omitempty"`
	LabTest   *model.LabExamination `json:"lab_test,omitempty"`
	Ecg       *model.EcgRecord      `json:"ecg_record,omitempty"`
	ChestPain *model.ChestPain      `json:"chest_pain,omitempty"`
	Images    []model.RetinalImage  `json:"images,omitempty"`
	Snapshot  *model.ScreeningDetailSnapshot `json:"snapshot,omitempty"`
}

func (s *ScreeningService) generateNo() string {
	return fmt.Sprintf("SCR%s%04d", time.Now().Format("20060102150405"), rand.Intn(10000))
}

func (s *ScreeningService) Create(patientID, doctorID int64, hospitalID *int64) (*model.ScreeningRecord, error) {
	rec := &model.ScreeningRecord{
		ScreeningNo: s.generateNo(),
		PatientID:   patientID,
		DoctorID:    &doctorID,
		HospitalID:  hospitalID,
		Status:      StatusPending,
	}
	if err := s.DB.Create(rec).Error; err != nil {
		return nil, err
	}
	return rec, nil
}

// Get 筛查详情。ctx 为 nil 时表示系统内部调用（不做权限限制，如异步算法任务）。
func (s *ScreeningService) Get(id int64, ctx *AccessContext) (*ScreeningDetail, error) {
	if !s.CanAccessScreening(id, ctx) {
		return nil, gorm.ErrRecordNotFound
	}
	var sc model.ScreeningRecord
	if err := s.DB.Where("id = ? AND deleted_at IS NULL", id).First(&sc).Error; err != nil {
		return nil, err
	}
	out := &ScreeningDetail{ScreeningRecord: sc}

	ps := &PatientService{DB: s.DB}
	if p, err := ps.getDetailByID(sc.PatientID); err == nil {
		out.Patient = p
	}

	var lab model.LabExamination
	if err := s.DB.Where("screening_id = ?", id).First(&lab).Error; err == nil {
		out.LabTest = &lab
	}
	var ecg model.EcgRecord
	if err := s.DB.Where("screening_id = ?", id).First(&ecg).Error; err == nil {
		out.Ecg = &ecg
	}
	var cp model.ChestPain
	if err := s.DB.Where("screening_id = ?", id).First(&cp).Error; err == nil {
		out.ChestPain = &cp
	}
	var imgs []model.RetinalImage
	_ = s.DB.Where("screening_id = ?", id).Order("id").Find(&imgs).Error
	out.Images = imgs

	var snap model.ScreeningDetailSnapshot
	if err := s.DB.Where("screening_id = ?", id).First(&snap).Error; err == nil {
		out.Snapshot = &snap
	}
	return out, nil
}

func (s *ScreeningService) List(page, size int, patientID *int64, status *int8, ctx *AccessContext) ([]model.ScreeningRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	q := s.DB.Model(&model.ScreeningRecord{}).Where("deleted_at IS NULL")
	q = s.applyScreeningScope(q, ctx)
	if patientID != nil {
		q = q.Where("patient_id = ?", *patientID)
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.ScreeningRecord
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// SaveClinicalPayload 与前端分步表单对齐
type SaveClinicalPayload struct {
	Patient         *model.Patient         `json:"patient"`
	MedicalHistory  *model.MedicalHistory  `json:"medical_history"`
	Medication      *model.Medication      `json:"medication"`
	LabTest         *model.LabExamination  `json:"lab_test"`
	EcgRecord       *model.EcgRecord       `json:"ecg_record"`
	ChestPain       *model.ChestPain       `json:"chest_pain"`
	ConsortiumScore *float64               `json:"cad_consortium_score"`
}

// ErrScreeningLocked 筛查已进入算法处理或之后阶段，资料被锁定。
var ErrScreeningLocked = fmt.Errorf("筛查已进入分析阶段，资料已锁定不可修改")

func (s *ScreeningService) SaveClinical(screeningID int64, p *SaveClinicalPayload) error {
	var sc model.ScreeningRecord
	if err := s.DB.First(&sc, screeningID).Error; err != nil {
		return err
	}
	// 状态保护：>= StatusProcessing 时拒绝修改临床资料
	if sc.Status >= StatusProcessing {
		return ErrScreeningLocked
	}
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if p.Patient != nil {
			p.Patient.ID = sc.PatientID
			if err := tx.Model(&model.Patient{}).Where("id = ?", sc.PatientID).Updates(map[string]interface{}{
				"gender":      p.Patient.Gender,
				"birth_date":  p.Patient.BirthDate,
				"weight":      p.Patient.Weight,
				"height":      p.Patient.Height,
				"name":        p.Patient.Name,
				"hospital_id": p.Patient.HospitalID,
			}).Error; err != nil {
				return err
			}
		}
		if p.MedicalHistory != nil {
			p.MedicalHistory.PatientID = sc.PatientID
			var old model.MedicalHistory
			if err := tx.Where("patient_id = ?", sc.PatientID).First(&old).Error; err == nil {
				p.MedicalHistory.ID = old.ID
				p.MedicalHistory.CreatedAt = old.CreatedAt
				if err := tx.Save(p.MedicalHistory).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(p.MedicalHistory).Error; err != nil {
					return err
				}
			}
		}
		if p.Medication != nil {
			p.Medication.PatientID = sc.PatientID
			var old model.Medication
			if err := tx.Where("patient_id = ?", sc.PatientID).First(&old).Error; err == nil {
				p.Medication.ID = old.ID
				p.Medication.CreatedAt = old.CreatedAt
				if err := tx.Save(p.Medication).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(p.Medication).Error; err != nil {
					return err
				}
			}
		}
		sid := screeningID
		if p.LabTest != nil {
			p.LabTest.PatientID = sc.PatientID
			p.LabTest.ScreeningID = &sid
			var old model.LabExamination
			if err := tx.Where("screening_id = ?", screeningID).First(&old).Error; err == nil {
				p.LabTest.ID = old.ID
				p.LabTest.CreatedAt = old.CreatedAt
				if err := tx.Save(p.LabTest).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(p.LabTest).Error; err != nil {
					return err
				}
			}
		}
		if p.EcgRecord != nil {
			p.EcgRecord.PatientID = sc.PatientID
			p.EcgRecord.ScreeningID = &sid
			var old model.EcgRecord
			if err := tx.Where("screening_id = ?", screeningID).First(&old).Error; err == nil {
				p.EcgRecord.ID = old.ID
				p.EcgRecord.CreatedAt = old.CreatedAt
				if err := tx.Save(p.EcgRecord).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(p.EcgRecord).Error; err != nil {
					return err
				}
			}
		}
		if p.ChestPain != nil {
			p.ChestPain.PatientID = sc.PatientID
			p.ChestPain.ScreeningID = &sid
			var old model.ChestPain
			if err := tx.Where("screening_id = ?", screeningID).First(&old).Error; err == nil {
				p.ChestPain.ID = old.ID
				p.ChestPain.CreatedAt = old.CreatedAt
				if err := tx.Save(p.ChestPain).Error; err != nil {
					return err
				}
			} else {
				if err := tx.Create(p.ChestPain).Error; err != nil {
					return err
				}
			}
		}
		// 仅当当前状态 < Processing 时，才把状态推进到 DataReady
		// 这样修改资料不会把 status=Result(3) 等覆盖回 1
		updates := map[string]interface{}{}
		if sc.Status < StatusProcessing {
			updates["status"] = StatusDataReady
		}
		if p.ConsortiumScore != nil {
			updates["cad_consortium_score"] = *p.ConsortiumScore
		}
		if len(updates) == 0 {
			return nil
		}
		return tx.Model(&model.ScreeningRecord{}).Where("id = ?", screeningID).Updates(updates).Error
	})
}

func derefFloat(p *float64) interface{} {
	if p == nil {
		return nil
	}
	return *p
}
func derefInt(p *int) interface{} {
	if p == nil {
		return nil
	}
	return *p
}

func (s *ScreeningService) buildClinicalData(det *ScreeningDetail) map[string]interface{} {
	p := det.Patient
	if p == nil {
		return map[string]interface{}{}
	}
	clinical := map[string]interface{}{
		"gender": p.Gender,
		"age":    0,
		"bmi":    nil,
		"weight": nil,
		"sbp":    nil,
		"dbp":    nil,
	}
	if a := p.Patient.Age(); a != nil {
		clinical["age"] = *a
	}
	if b := p.Patient.BMI(); b != nil {
		clinical["bmi"] = *b
	}
	if p.Patient.Weight != nil {
		clinical["weight"] = *p.Patient.Weight
	}
	if det.LabTest != nil {
		clinical["sbp"] = derefInt(det.LabTest.SBP)
		clinical["dbp"] = derefInt(det.LabTest.DBP)
		clinical["wbc"] = derefFloat(det.LabTest.Wbc)
		clinical["alb"] = derefFloat(det.LabTest.Alb)
		clinical["tc"] = derefFloat(det.LabTest.Tc)
		clinical["tg"] = derefFloat(det.LabTest.Tg)
		clinical["ldl_c"] = derefFloat(det.LabTest.LdlC)
		clinical["hdl_c"] = derefFloat(det.LabTest.HdlC)
		clinical["creatinine"] = derefFloat(det.LabTest.Creatinine)
		clinical["fbg"] = derefFloat(det.LabTest.Fbg)
	}
	if p.MedicalHistory != nil {
		clinical["hypertension"] = p.MedicalHistory.Hypertension
		clinical["diabetes_mellitus"] = p.MedicalHistory.DiabetesMellitus
		clinical["smoking"] = p.MedicalHistory.Smoking
		clinical["cerebral_infarction"] = p.MedicalHistory.CerebralInfarction
		clinical["heart_failure"] = p.MedicalHistory.HeartFailure
	}
	if p.Medication != nil {
		clinical["beta_blockers"] = p.Medication.BetaBlockers
		clinical["acei_or_arb"] = p.Medication.AceiOrArb
		clinical["mra"] = p.Medication.Mra
		clinical["diuretics"] = p.Medication.Diuretics
		clinical["ccb"] = p.Medication.Ccb
		clinical["antiplatelet"] = p.Medication.Antiplatelet
		clinical["anticoagulant"] = p.Medication.Anticoagulant
		clinical["statin"] = p.Medication.Statin
		clinical["insulin"] = p.Medication.Insulin
		clinical["oral_hypoglycemic"] = p.Medication.OralHypoglycemic
		clinical["glp1"] = p.Medication.Glp1
	}
	if det.Ecg != nil {
		clinical["hr"] = derefInt(det.Ecg.Hr)
		clinical["pr_interval"] = derefInt(det.Ecg.PrInterval)
		clinical["qrs_duration"] = derefInt(det.Ecg.QrsDuration)
		clinical["qt_interval"] = derefInt(det.Ecg.QtInterval)
		clinical["rv5"] = derefFloat(det.Ecg.Rv5)
		clinical["sv1"] = derefFloat(det.Ecg.Sv1)
		clinical["rv5_sv1"] = derefFloat(det.Ecg.Rv5Sv1)
		clinical["st_segment_change"] = det.Ecg.StSegmentChange
		clinical["pathologic_q_wave"] = det.Ecg.PathologicQWave
		clinical["t_wave_inversion"] = det.Ecg.TWaveInversion
	}
	if det.ChestPain != nil {
		cp := det.ChestPain
		clinical["left_precordial"] = cp.LeftPrecordial
		clinical["right_chest"] = cp.RightChest
		clinical["left_shoulder"] = cp.LeftShoulder
		clinical["left_upper_arm"] = cp.LeftUpperArm
		clinical["neck"] = cp.Neck
		clinical["back"] = cp.Back
		clinical["abdominal"] = cp.Abdominal
		clinical["other_location"] = cp.OtherLocation
		clinical["crushing_pain"] = cp.CrushingPain
		clinical["dull_pain"] = cp.DullPain
		clinical["sore_pain"] = cp.SorePain
		clinical["burning_pain"] = cp.BurningPain
		clinical["stabbing_pain"] = cp.StabbingPain
		clinical["pricking_pain"] = cp.PrickingPain
		clinical["duration"] = cp.Duration
		clinical["aggravating_factor"] = cp.AggravatingFactor
		clinical["relieving_factor"] = cp.RelievingFactor
	}
	return clinical
}

func (s *ScreeningService) buildRetinalURLs(images []model.RetinalImage) map[string]interface{} {
	left := map[string]interface{}{"oct": nil, "octa": nil, "projection": nil}
	right := map[string]interface{}{"oct": nil, "octa": nil, "projection": nil}
	base := s.PublicBaseURL
	for _, im := range images {
		url := base + im.FilePath
		var bucket map[string]interface{}
		if im.EyeSide == 1 {
			bucket = left
		} else {
			bucket = right
		}
		switch im.ImageType {
		case 1:
			bucket["oct"] = url
		case 2:
			bucket["octa"] = url
		case 3:
			bucket["projection"] = url
		}
	}
	return map[string]interface{}{"left_eye": left, "right_eye": right}
}

func toJSON(v interface{}) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// SubmitResult Submit 的返回值，前端用 task_id 轮询状态。
type SubmitResult struct {
	ScreeningID int64  `json:"screening_id"`
	TaskID      string `json:"task_id"`
	Status      string `json:"status"`  // queued / running
	Message     string `json:"message"`
}

// Submit 提交筛查到异步任务池。立即返回 task_id，前端轮询 GET /screenings/:id 查询。
//
// 流程：
//   1. 收集临床数据 + 图像 URL → 构建快照
//   2. 把状态置为 Processing，避免重复提交
//   3. 提交到 task.Pool（如果队列满，回滚状态并返回错误）
//   4. Worker 后台执行，写回 cad_probability / risk_level / 状态
func (s *ScreeningService) Submit(screeningID int64, operatorID int64) (*SubmitResult, error) {
	det, err := s.Get(screeningID, nil)
	if err != nil {
		return nil, err
	}
	if det.Status == StatusProcessing {
		return nil, fmt.Errorf("正在分析中，请稍候")
	}

	clinical := s.buildClinicalData(det)
	imgPayload := s.buildRetinalURLs(det.Images)
	input := map[string]interface{}{
		"clinical_data":  clinical,
		"retinal_images": imgPayload,
	}

	// 写入快照（用于审计与复现）
	clinicalBytes, _ := json.Marshal(clinical)
	imgIDs := make([]int64, 0, len(det.Images))
	for _, im := range det.Images {
		imgIDs = append(imgIDs, im.ID)
	}
	imgIDBytes, _ := json.Marshal(imgIDs)
	snap := model.ScreeningDetailSnapshot{
		ScreeningID:    screeningID,
		ClinicalJSON:   string(clinicalBytes),
		ImageIDs:       ptrJSON(string(imgIDBytes)),
		AlgorithmInput: ptrJSON(toJSON(input)),
	}
	var oldSnap model.ScreeningDetailSnapshot
	if err := s.DB.Where("screening_id = ?", screeningID).First(&oldSnap).Error; err == nil {
		_ = s.DB.Model(&model.ScreeningDetailSnapshot{}).Where("id = ?", oldSnap.ID).Updates(map[string]interface{}{
			"clinical_json":   snap.ClinicalJSON,
			"image_ids":       snap.ImageIDs,
			"algorithm_input": snap.AlgorithmInput,
		}).Error
	} else {
		_ = s.DB.Create(&snap)
	}

	// 状态置为"处理中"
	if err := s.DB.Model(&model.ScreeningRecord{}).
		Where("id = ?", screeningID).
		Update("status", StatusProcessing).Error; err != nil {
		return nil, err
	}

	// 构建任务并提交到池
	predTask := &PredictTask{
		ScreeningID:   screeningID,
		PatientID:     det.PatientID,
		ClinicalData:  clinical,
		RetinalImages: imgPayload,
		DB:            s.DB,
		Algo:          s.Algo,
		Audit:         s.Audit,
	}

	if s.Pool == nil {
		// 兼容老路径：未配置 Pool 时回退为同 goroutine 直接 fire-and-forget
		log.Printf("[screening] Pool 未配置，使用裸 goroutine 兜底")
		go func() { _ = predTask.Run(context.Background()) }()
		return &SubmitResult{
			ScreeningID: screeningID,
			TaskID:      predTask.ID(),
			Status:      "running",
			Message:     "已提交（无任务池模式）",
		}, nil
	}

	if err := s.Pool.Submit(predTask); err != nil {
		// 提交失败：回滚状态
		_ = s.DB.Model(&model.ScreeningRecord{}).
			Where("id = ?", screeningID).
			Update("status", StatusDataReady).Error
		if s.Audit != nil {
			sid := screeningID
			s.Audit.Log(&audit.Entry{
				UserID:     &operatorID,
				Module:     "screening",
				Action:     "submit_rejected",
				TargetType: "screening",
				TargetID:   &sid,
				Detail:     map[string]any{"error": err.Error()},
			})
		}
		return nil, fmt.Errorf("任务池繁忙: %w", err)
	}

	if s.Audit != nil {
		sid := screeningID
		s.Audit.Log(&audit.Entry{
			UserID:     &operatorID,
			Module:     "screening",
			Action:     "submit_enqueued",
			TargetType: "screening",
			TargetID:   &sid,
			Detail:     map[string]any{"task_id": predTask.ID()},
		})
	}

	return &SubmitResult{
		ScreeningID: screeningID,
		TaskID:      predTask.ID(),
		Status:      "queued",
		Message:     "已加入分析队列，请稍后查询结果",
	}, nil
}

// QueryTaskStatus 查询某筛查对应的任务运行状态（内存级），找不到时回退用 DB 状态字段判断。
func (s *ScreeningService) QueryTaskStatus(screeningID int64) string {
	if s.Pool != nil {
		taskID := fmt.Sprintf("predict-%d", screeningID)
		if status, ok := s.Pool.QueryStatus(taskID); ok {
			return status.String()
		}
	}
	// fallback: 从 DB 推断
	var sc model.ScreeningRecord
	if err := s.DB.Select("status").First(&sc, screeningID).Error; err != nil {
		return "unknown"
	}
	switch sc.Status {
	case StatusProcessing:
		return "running"
	case StatusResult, StatusReviewed, StatusReport:
		return "succeeded"
	default:
		return "queued"
	}
}

func ptrJSON(s string) *string { return &s }

func (s *ScreeningService) Review(screeningID, reviewerID int64, pass bool, comment string) error {
	updates := map[string]interface{}{
		"reviewed_by":    reviewerID,
		"reviewed_at":    time.Now(),
		"review_comment": comment,
	}
	if pass {
		updates["status"] = StatusReviewed
	} else {
		updates["status"] = StatusResult
	}
	return s.DB.Model(&model.ScreeningRecord{}).Where("id = ?", screeningID).Updates(updates).Error
}

func (s *ScreeningService) DashboardStats(ctx *AccessContext) (map[string]interface{}, error) {
	pq := s.DB.Model(&model.Patient{}).Where("deleted_at IS NULL")
	pq = applyPatientScope(pq, ctx)
	var patients int64
	_ = pq.Count(&patients).Error

	sq := s.DB.Model(&model.ScreeningRecord{}).Where("deleted_at IS NULL")
	sq = s.applyScreeningScope(sq, ctx)
	var screenings int64
	_ = sq.Count(&screenings).Error

	pendingQ := s.DB.Model(&model.ScreeningRecord{}).Where("deleted_at IS NULL AND status < ?", StatusResult)
	pendingQ = s.applyScreeningScope(pendingQ, ctx)
	var pending int64
	_ = pendingQ.Count(&pending).Error

	doneQ := s.DB.Model(&model.ScreeningRecord{}).Where("deleted_at IS NULL AND status >= ?", StatusResult)
	doneQ = s.applyScreeningScope(doneQ, ctx)
	var done int64
	_ = doneQ.Count(&done).Error

	return map[string]interface{}{
		"patient_count":    patients,
		"screening_count":  screenings,
		"pending_analysis": pending,
		"with_result":      done,
	}, nil
}
