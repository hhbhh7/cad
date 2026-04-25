package model

import "time"

//眼底图像表
type RetinalImage struct {
	ID           int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID    int64      `gorm:"not null;index:idx_patient;comment:患者ID" json:"patient_id"`
	ScreeningID  *int64     `gorm:"index:idx_screening;comment:关联筛查记录ID" json:"screening_id"`
	EyeSide      int8       `gorm:"type:tinyint;not null;comment:眼别: 1=左眼, 2=右眼" json:"eye_side"`
	ImageType    int8       `gorm:"type:tinyint;not null;index:idx_type;comment:图像类型: 1=OCT, 2=OCTA, 3=Projection Map" json:"image_type"`
	FilePath     string     `gorm:"type:varchar(500);not null;comment:文件存储路径(MinIO/OSS)" json:"file_path"`
	FileName     *string    `gorm:"type:varchar(200);comment:原始文件名"`
	FileSize     *int64     `gorm:"comment:文件大小(bytes)"`
	FileFormat   *string    `gorm:"type:varchar(20);comment:文件格式(DICOM/PNG/TIFF)"`
	DeviceModel  *string    `gorm:"type:varchar(100);comment:设备型号(AngioVue/YG-100K PRO)"`
	DeviceVendor *string    `gorm:"type:varchar(100);comment:设备厂商(Optovue/TowardPi)"`
	FovWidth     *float64   `gorm:"type:decimal(4,1);comment:视野宽度(mm)"`
	FovHeight    *float64   `gorm:"type:decimal(4,1);comment:视野高度(mm)"`
	QualityScore *int       `gorm:"type:int;comment:图像质量评分"`
	IsQualified  int8       `gorm:"type:tinyint;default:1;comment:图像是否合格: 0=否, 1=是"`
	CaptureDate  *time.Time `gorm:"type:date;comment:拍摄日期"`
	UploadedBy   *int64     `gorm:"comment:上传者ID"`
	CreatedAt    time.Time  `gorm:"autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"autoUpdateTime"`
}

func (RetinalImage) TableName() string {
	return "retinal_image"
}
