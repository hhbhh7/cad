package model

import "time"

//筛查记录表
type ScreeningRecord struct {
	ID          int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	ScreeningNo string `gorm:"type:varchar(50);not null;uniqueIndex;comment:筛查编号" json:"screening_no"`
	PatientID   int64  `gorm:"not null;index:idx_patient;comment:患者ID" json:"patient_id"`
	DoctorID    *int64 `gorm:"comment:负责医生ID" json:"doctor_id"`
	HospitalID  *int64 `gorm:"comment:筛查医院ID" json:"hospital_id"`
	// 筛查状态
	Status int8 `gorm:"type:tinyint;not null;default:0;index:idx_status;comment:状态: 0=待完善资料, 1=资料已完善, 2=算法处理中, 3=已出结果, 4=已审核, 5=已生成报告" json:"status"`
	// 算法调用相关
	AlgorithmVersion  *string    `gorm:"type:varchar(50);comment:算法版本号" json:"algorithm_version"`
	AlgorithmCalledAt *time.Time `gorm:"comment:算法调用时间" json:"algorithm_called_at"`
	AlgorithmCostMs   *int       `gorm:"type:int;comment:算法耗时(毫秒)" json:"algorithm_cost_ms"`
	// 筛查结果
	CadProbability *float64 `gorm:"type:decimal(5,4);comment:CAD概率(0-1)" json:"cad_probability"`
	CadResult      *int8    `gorm:"type:tinyint;comment:筛查结果: 0=正常(Non-CAD), 1=冠心病(CAD)" json:"cad_result"`
	RiskLevel      *int8    `gorm:"type:tinyint;comment:风险等级: 1=低风险, 2=中风险, 3=高风险" json:"risk_level"`
	// CAD consortium临床评分
	CadConsortiumScore *float64 `gorm:"type:decimal(5,2);comment:CAD consortium预测概率(%)" json:"cad_consortium_score"`
	// 审核
	ReviewedBy    *int64     `gorm:"comment:审核医生ID" json:"reviewed_by"`
	ReviewedAt    *time.Time `gorm:"comment:审核时间" json:"reviewed_at"`
	ReviewComment *string    `gorm:"type:text;comment:审核意见" json:"review_comment"`
	// 报告
	ReportPath *string `gorm:"type:varchar(500);comment:报告PDF路径" json:"report_path"`
	// 数据集金标准（仅对学术验证数据有值，真实临床记录为 NULL）
	GroundTruth   *int8      `gorm:"type:tinyint;comment:真实诊断金标准: 0=无CAD, 1=CAD, NULL=未知(真实临床)" json:"ground_truth"`
	GroundSource  *string    `gorm:"type:varchar(50);comment:金标准来源: chd_dataset / manual / NULL" json:"ground_source"`
	ScreeningDate *time.Time `gorm:"type:date;index:idx_date;comment:筛查日期" json:"screening_date"`
	CreatedAt     time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"default:null" json:"-"`
}

func (ScreeningRecord) TableName() string {
	return "screening_record"
}
