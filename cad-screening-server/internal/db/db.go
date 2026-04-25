package db

import (
	"fmt"

	"cad-screening/internal/config"
	"cad-screening/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// New 根据配置创建并返回 GORM DB 实例。
// 调用方负责在程序退出时关闭连接：
//
//	sqlDB, _ := db.DB(); sqlDB.Close()
func New(cfg *config.DatabaseConfig, logMode logger.LogLevel) (*gorm.DB, error) {
	// DisableDatetimePrecision: 避免 datetime(3)+DEFAULT current_timestamp 在部分 MySQL/MariaDB 上报 1067
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                      cfg.DSN(),
		DisableDatetimePrecision: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logMode),
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层 sql.DB 失败: %w", err)
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	if err := migrate(db); err != nil {
		return nil, err
	}

	return db, nil
}

// migrate 自动同步所有表结构。
func migrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&model.Hospital{},
		&model.User{},
		&model.Patient{},
		&model.MedicalHistory{},
		&model.Medication{},
		&model.ScreeningRecord{},
		&model.ScreeningDetailSnapshot{},
		&model.LabExamination{},
		&model.EcgRecord{},
		&model.ChestPain{},
		&model.RetinalImage{},
		&model.OperationLog{},
	)
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %w", err)
	}
	return nil
}
