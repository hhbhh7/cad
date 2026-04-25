package service

import (
	"cad-screening/internal/model"

	"gorm.io/gorm"
)

// AccessContext 数据范围：管理员(role=1)看全部；医生/技师看本院患者或本人录入的患者，以及本人负责的筛查。
type AccessContext struct {
	Role       int8
	UserID     int64
	HospitalID *int64
}

// applyPatientScope 用于 Model(&Patient{}) 的查询链上追加条件（患者表字段）。
func applyPatientScope(db *gorm.DB, ctx *AccessContext) *gorm.DB {
	if ctx == nil || ctx.Role == 1 {
		return db
	}
	if ctx.HospitalID != nil {
		return db.Where("(hospital_id = ?) OR (created_by = ?)", *ctx.HospitalID, ctx.UserID)
	}
	return db.Where("created_by = ?", ctx.UserID)
}

func patientMatchesScope(p *model.Patient, ctx *AccessContext) bool {
	if ctx == nil || ctx.Role == 1 {
		return true
	}
	if p.CreatedBy != nil && *p.CreatedBy == ctx.UserID {
		return true
	}
	if ctx.HospitalID != nil && p.HospitalID != nil && *p.HospitalID == *ctx.HospitalID {
		return true
	}
	return false
}

// CanAccessPatient 判断当前用户是否可访问该患者（读/改/删）。
func (s *PatientService) CanAccessPatient(patientID int64, ctx *AccessContext) bool {
	if ctx == nil || ctx.Role == 1 {
		return true
	}
	var p model.Patient
	err := s.DB.Select("hospital_id", "created_by").Where("id = ? AND deleted_at IS NULL", patientID).First(&p).Error
	if err != nil {
		return false
	}
	return patientMatchesScope(&p, ctx)
}

// screeningScopeSubquery 返回「可见患者」id 子查询，用于筛查表 IN (...)
func (s *ScreeningService) screeningPatientIDSubquery(ctx *AccessContext) *gorm.DB {
	sub := s.DB.Model(&model.Patient{}).Select("id").Where("deleted_at IS NULL")
	return applyPatientScope(sub, ctx)
}

// applyScreeningScope 在 Model(&ScreeningRecord{}) 上追加：负责医生为本人的，或患者在本院/本人录入范围内。
func (s *ScreeningService) applyScreeningScope(db *gorm.DB, ctx *AccessContext) *gorm.DB {
	if ctx == nil || ctx.Role == 1 {
		return db
	}
	sub := s.screeningPatientIDSubquery(ctx)
	return db.Where("doctor_id = ? OR patient_id IN (?)", ctx.UserID, sub)
}

// CanAccessScreening 是否可查看/操作该条筛查（含上传、保存临床、提交等）。
func (s *ScreeningService) CanAccessScreening(screeningID int64, ctx *AccessContext) bool {
	if ctx == nil || ctx.Role == 1 {
		return true
	}
	var sc model.ScreeningRecord
	if err := s.DB.Select("patient_id", "doctor_id").Where("id = ? AND deleted_at IS NULL", screeningID).First(&sc).Error; err != nil {
		return false
	}
	if sc.DoctorID != nil && *sc.DoctorID == ctx.UserID {
		return true
	}
	ps := &PatientService{DB: s.DB}
	return ps.CanAccessPatient(sc.PatientID, ctx)
}
