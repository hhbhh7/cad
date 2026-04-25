package model

import "time"

//胸痛症状表
type ChestPain struct {
	ID          int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID   int64  `gorm:"not null;index:idx_patient;comment:患者ID" json:"patient_id"`
	ScreeningID *int64 `gorm:"index:idx_screening;comment:关联筛查记录ID" json:"screening_id"`
	// 疼痛部位(多选)
	LeftPrecordial int8 `gorm:"type:tinyint;default:0;comment:左胸前区" json:"left_precordial"`
	RightChest     int8 `gorm:"type:tinyint;default:0;comment:右胸" json:"right_chest"`
	LeftShoulder   int8 `gorm:"type:tinyint;default:0;comment:左肩" json:"left_shoulder"`
	LeftUpperArm   int8 `gorm:"type:tinyint;default:0;comment:左上臂" json:"left_upper_arm"`
	Neck           int8 `gorm:"type:tinyint;default:0;comment:颈部" json:"neck"`
	Back           int8 `gorm:"type:tinyint;default:0;comment:背部" json:"back"`
	Abdominal      int8 `gorm:"type:tinyint;default:0;comment:腹部" json:"abdominal"`
	OtherLocation  int8 `gorm:"type:tinyint;default:0;comment:其他部位" json:"other_location"`
	// 疼痛性质(多选)
	CrushingPain int8 `gorm:"type:tinyint;default:0;comment:压榨性疼痛" json:"crushing_pain"`
	DullPain     int8 `gorm:"type:tinyint;default:0;comment:闷痛" json:"dull_pain"`
	SorePain     int8 `gorm:"type:tinyint;default:0;comment:酸痛" json:"sore_pain"`
	BurningPain  int8 `gorm:"type:tinyint;default:0;comment:灼痛" json:"burning_pain"`
	StabbingPain int8 `gorm:"type:tinyint;default:0;comment:刺痛" json:"stabbing_pain"`
	PrickingPain int8 `gorm:"type:tinyint;default:0;comment:针刺痛" json:"pricking_pain"`
	// 持续时间
	Duration int8 `gorm:"type:tinyint;default:0;comment:持续时间: 0=无胸痛, 1=<1min, 2=1-15min, 3=15-30min, 4=>30min" json:"duration"`
	// 诱发因素
	AggravatingFactor int8 `gorm:"type:tinyint;default:0;comment:诱发因素: 0=无胸痛, 1=无明显诱因, 2=活动中, 3=活动后" json:"aggravating_factor"`
	// 缓解因素
	RelievingFactor int8      `gorm:"type:tinyint;default:0;comment:缓解因素: 0=无胸痛, 1=无明显缓解, 2=<1min, 3=1-15min, 4=>15min含硝酸甘油" json:"relieving_factor"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ChestPain) TableName() string {
	return "chest_pain"
}
