package service

import (
	"time"

	"cad-screening/internal/model"

	"gorm.io/gorm"
)

type PatientService struct {
	DB *gorm.DB
}

// PatientDetail 患者详情（含计算字段与关联）
type PatientDetail struct {
	model.Patient
	MedicalHistory *model.MedicalHistory `json:"medical_history,omitempty"`
	Medication     *model.Medication     `json:"medication,omitempty"`
	Hospital       *model.Hospital       `json:"hospital,omitempty"`
	AgeVal         *int                  `json:"age,omitempty"`
	BMIVal         *float64              `json:"bmi,omitempty"`
}

func (s *PatientService) List(page, size int, keyword string, ctx *AccessContext) ([]model.Patient, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	q := s.DB.Model(&model.Patient{}).Where("deleted_at IS NULL")
	q = applyPatientScope(q, ctx)
	if keyword != "" {
		kw := "%" + keyword + "%"
		q = q.Where("patient_no LIKE ? OR name LIKE ?", kw, kw)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Patient
	if err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *PatientService) GetDetail(id int64, ctx *AccessContext) (*PatientDetail, error) {
	if !s.CanAccessPatient(id, ctx) {
		return nil, gorm.ErrRecordNotFound
	}
	return s.getDetailByID(id)
}

// getDetailByID 仅加载患者详情，不做权限判断；调用方须已校验访问权（如筛查详情在 CanAccessScreening 通过后调用）。
func (s *PatientService) getDetailByID(id int64) (*PatientDetail, error) {
	var p model.Patient
	if err := s.DB.Where("id = ? AND deleted_at IS NULL", id).First(&p).Error; err != nil {
		return nil, err
	}
	d := &PatientDetail{Patient: p}
	d.AgeVal = p.Age()
	d.BMIVal = p.BMI()

	var mh model.MedicalHistory
	if err := s.DB.Where("patient_id = ?", id).First(&mh).Error; err == nil {
		d.MedicalHistory = &mh
	}
	var med model.Medication
	if err := s.DB.Where("patient_id = ?", id).First(&med).Error; err == nil {
		d.Medication = &med
	}
	if p.HospitalID != nil {
		var h model.Hospital
		if err := s.DB.First(&h, *p.HospitalID).Error; err == nil {
			d.Hospital = &h
		}
	}
	return d, nil
}

func (s *PatientService) Create(p *model.Patient) error {
	return s.DB.Create(p).Error
}

func (s *PatientService) Update(p *model.Patient, ctx *AccessContext) error {
	if !s.CanAccessPatient(p.ID, ctx) {
		return gorm.ErrRecordNotFound
	}
	return s.DB.Model(&model.Patient{}).Where("id = ? AND deleted_at IS NULL", p.ID).Updates(p).Error
}

func (s *PatientService) SoftDelete(id int64, ctx *AccessContext) error {
	if !s.CanAccessPatient(id, ctx) {
		return gorm.ErrRecordNotFound
	}
	now := time.Now()
	return s.DB.Model(&model.Patient{}).Where("id = ?", id).Update("deleted_at", now).Error
}
