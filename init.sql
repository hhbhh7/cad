USE cad_screening;

-- 1. 医院
CREATE TABLE IF NOT EXISTS `hospital` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(200) NOT NULL COMMENT '医院名称',
  `code` VARCHAR(50) DEFAULT NULL COMMENT '医院编码',
  `address` VARCHAR(500) DEFAULT NULL COMMENT '地址',
  `contact_phone` VARCHAR(20) DEFAULT NULL COMMENT '联系电话',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_code` (`code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. 用户
CREATE TABLE IF NOT EXISTS `sys_user` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `username` VARCHAR(50) NOT NULL COMMENT '用户名',
  `password` VARCHAR(255) NOT NULL COMMENT '密码(bcrypt加密)',
  `real_name` VARCHAR(100) DEFAULT NULL COMMENT '真实姓名',
  `role` TINYINT NOT NULL DEFAULT 2 COMMENT '角色: 1=管理员, 2=医生, 3=影像技师',
  `hospital_id` BIGINT DEFAULT NULL COMMENT '所属医院ID',
  `phone` VARCHAR(20) DEFAULT NULL COMMENT '手机号',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '状态: 0=禁用, 1=启用',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` DATETIME(3) DEFAULT NULL COMMENT '软删除',
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_username` (`username`),
  KEY `idx_hospital` (`hospital_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. 患者
CREATE TABLE IF NOT EXISTS `patient` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_no` VARCHAR(50) NOT NULL COMMENT '患者编号',
  `name` VARCHAR(100) DEFAULT NULL COMMENT '姓名',
  `gender` TINYINT NOT NULL COMMENT '性别: 0=女, 1=男',
  `birth_date` DATE DEFAULT NULL COMMENT '出生日期',
  `weight` DECIMAL(5,1) DEFAULT NULL COMMENT '体重(kg)',
  `height` DECIMAL(5,1) DEFAULT NULL COMMENT '身高(cm)',
  `hospital_id` BIGINT DEFAULT NULL COMMENT '来源医院',
  `created_by` BIGINT DEFAULT NULL COMMENT '录入医生ID',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_patient_no` (`patient_no`),
  KEY `idx_hospital` (`hospital_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. 既往病史
CREATE TABLE IF NOT EXISTS `medical_history` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `hypertension` TINYINT DEFAULT 0 COMMENT '高血压: 0=否, 1=是',
  `diabetes_mellitus` TINYINT DEFAULT 0 COMMENT '糖尿病: 0=否, 1=是',
  `smoking` TINYINT DEFAULT 0 COMMENT '吸烟: 0=否, 1=是',
  `cerebral_infarction` TINYINT DEFAULT 0 COMMENT '脑梗塞: 0=否, 1=是',
  `heart_failure` TINYINT DEFAULT 0 COMMENT '心力衰竭: 0=否, 1=是',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_patient` (`patient_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. 用药记录
CREATE TABLE IF NOT EXISTS `medication` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `beta_blockers` TINYINT DEFAULT 0 COMMENT 'β受体阻滞剂',
  `acei_or_arb` TINYINT DEFAULT 0 COMMENT 'ACEI/ARB',
  `mra` TINYINT DEFAULT 0 COMMENT 'MRA(醛固酮受体拮抗剂)',
  `diuretics` TINYINT DEFAULT 0 COMMENT '利尿剂',
  `ccb` TINYINT DEFAULT 0 COMMENT 'CCB(钙通道阻滞剂)',
  `antiplatelet` TINYINT DEFAULT 0 COMMENT '抗血小板药',
  `anticoagulant` TINYINT DEFAULT 0 COMMENT '抗凝药',
  `statin` TINYINT DEFAULT 0 COMMENT '他汀类',
  `insulin` TINYINT DEFAULT 0 COMMENT '胰岛素',
  `oral_hypoglycemic` TINYINT DEFAULT 0 COMMENT '口服降糖药',
  `glp1` TINYINT DEFAULT 0 COMMENT 'GLP-1受体激动剂',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_patient` (`patient_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. 筛查记录
CREATE TABLE IF NOT EXISTS `screening_record` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `screening_no` VARCHAR(50) NOT NULL COMMENT '筛查编号',
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `doctor_id` BIGINT DEFAULT NULL COMMENT '负责医生ID',
  `hospital_id` BIGINT DEFAULT NULL COMMENT '筛查医院ID',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '状态: 0=待完善, 1=资料已完善, 2=处理中, 3=已出结果, 4=已审核, 5=已生成报告',
  `algorithm_version` VARCHAR(50) DEFAULT NULL COMMENT '算法版本号',
  `algorithm_called_at` DATETIME(3) DEFAULT NULL COMMENT '算法调用时间',
  `algorithm_cost_ms` INT DEFAULT NULL COMMENT '算法耗时(毫秒)',
  `cad_probability` DECIMAL(5,4) DEFAULT NULL COMMENT 'CAD概率(0-1)',
  `cad_result` TINYINT DEFAULT NULL COMMENT '筛查结果: 0=正常, 1=冠心病',
  `risk_level` TINYINT DEFAULT NULL COMMENT '风险等级: 1=低, 2=中, 3=高',
  `cad_consortium_score` DECIMAL(5,2) DEFAULT NULL COMMENT 'CAD consortium预测概率(%)',
  `reviewed_by` BIGINT DEFAULT NULL COMMENT '审核医生ID',
  `reviewed_at` DATETIME(3) DEFAULT NULL COMMENT '审核时间',
  `review_comment` TEXT DEFAULT NULL COMMENT '审核意见',
  `report_path` VARCHAR(500) DEFAULT NULL COMMENT '报告PDF路径',
  `screening_date` DATE DEFAULT NULL COMMENT '筛查日期',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_screening_no` (`screening_no`),
  KEY `idx_patient` (`patient_id`),
  KEY `idx_status` (`status`),
  KEY `idx_date` (`screening_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 7. 筛查快照
CREATE TABLE IF NOT EXISTS `screening_detail_snapshot` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `screening_id` BIGINT NOT NULL COMMENT '筛查记录ID',
  `clinical_json` JSON NOT NULL COMMENT '临床指标JSON快照(完整45项)',
  `image_ids` JSON DEFAULT NULL COMMENT '关联的图像ID列表',
  `algorithm_input` JSON DEFAULT NULL COMMENT '实际传给算法的输入参数JSON',
  `algorithm_output` JSON DEFAULT NULL COMMENT '算法返回的原始结果JSON',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_screening` (`screening_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 8. 血液检验
CREATE TABLE IF NOT EXISTS `lab_test` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `screening_id` BIGINT DEFAULT NULL COMMENT '关联筛查记录ID',
  `wbc` DECIMAL(5,2) DEFAULT NULL COMMENT 'WBC白细胞(10^9/L)',
  `alb` DECIMAL(5,2) DEFAULT NULL COMMENT '白蛋白ALB(g/L)',
  `tc` DECIMAL(5,2) DEFAULT NULL COMMENT '总胆固醇TC(mmol/L)',
  `tg` DECIMAL(5,2) DEFAULT NULL COMMENT '甘油三酯TG(mmol/L)',
  `ldl_c` DECIMAL(5,2) DEFAULT NULL COMMENT '低密度脂蛋白LDL-C(mmol/L)',
  `hdl_c` DECIMAL(5,2) DEFAULT NULL COMMENT '高密度脂蛋白HDL-C(mmol/L)',
  `creatinine` DECIMAL(6,1) DEFAULT NULL COMMENT '肌酐(umol/L)',
  `fbg` DECIMAL(5,2) DEFAULT NULL COMMENT '空腹血糖FBG(mmol/L)',
  `sbp` INT DEFAULT NULL COMMENT '收缩压(mmHg)',
  `dbp` INT DEFAULT NULL COMMENT '舒张压(mmHg)',
  `test_date` DATE DEFAULT NULL COMMENT '检查日期',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_patient` (`patient_id`),
  KEY `idx_screening` (`screening_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 9. 心电图
CREATE TABLE IF NOT EXISTS `ecg_record` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `screening_id` BIGINT DEFAULT NULL COMMENT '关联筛查记录ID',
  `hr` INT DEFAULT NULL COMMENT '心率(次/分)',
  `pr_interval` INT DEFAULT NULL COMMENT 'P-R间期(ms)',
  `qrs_duration` INT DEFAULT NULL COMMENT 'QRS时限(ms)',
  `qt_interval` INT DEFAULT NULL COMMENT 'QT间期(ms)',
  `rv5` DECIMAL(4,2) DEFAULT NULL COMMENT 'RV5(mV)',
  `sv1` DECIMAL(4,2) DEFAULT NULL COMMENT 'SV1(mV)',
  `rv5_sv1` DECIMAL(4,2) DEFAULT NULL COMMENT 'RV5+SV1(mV)',
  `st_segment_change` TINYINT DEFAULT 0 COMMENT 'ST段改变: 0=无, 1=压低, 2=抬高',
  `pathologic_q_wave` TINYINT DEFAULT 0 COMMENT '病理性Q波: 0=否, 1=是',
  `t_wave_inversion` TINYINT DEFAULT 0 COMMENT 'T波倒置: 0=否, 1=是',
  `ecg_date` DATE DEFAULT NULL COMMENT '心电图日期',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_patient` (`patient_id`),
  KEY `idx_screening` (`screening_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 10. 胸痛
CREATE TABLE IF NOT EXISTS `chest_pain` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `screening_id` BIGINT DEFAULT NULL COMMENT '关联筛查记录ID',
  `left_precordial` TINYINT DEFAULT 0 COMMENT '左胸前区',
  `right_chest` TINYINT DEFAULT 0 COMMENT '右胸',
  `left_shoulder` TINYINT DEFAULT 0 COMMENT '左肩',
  `left_upper_arm` TINYINT DEFAULT 0 COMMENT '左上臂',
  `neck` TINYINT DEFAULT 0 COMMENT '颈部',
  `back` TINYINT DEFAULT 0 COMMENT '背部',
  `abdominal` TINYINT DEFAULT 0 COMMENT '腹部',
  `other_location` TINYINT DEFAULT 0 COMMENT '其他部位',
  `crushing_pain` TINYINT DEFAULT 0 COMMENT '压榨性疼痛',
  `dull_pain` TINYINT DEFAULT 0 COMMENT '闷痛',
  `sore_pain` TINYINT DEFAULT 0 COMMENT '酸痛',
  `burning_pain` TINYINT DEFAULT 0 COMMENT '灼痛',
  `stabbing_pain` TINYINT DEFAULT 0 COMMENT '刺痛',
  `pricking_pain` TINYINT DEFAULT 0 COMMENT '针刺痛',
  `duration` TINYINT DEFAULT 0 COMMENT '持续时间: 0=无, 1=<1min, 2=1-15min, 3=15-30min, 4=>30min',
  `aggravating_factor` TINYINT DEFAULT 0 COMMENT '诱发因素: 0=无, 1=无明显诱因, 2=活动中, 3=活动后',
  `relieving_factor` TINYINT DEFAULT 0 COMMENT '缓解因素: 0=无, 1=无明显缓解, 2=<1min, 3=1-15min, 4=>15min',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_patient` (`patient_id`),
  KEY `idx_screening` (`screening_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 11. 眼底图像
CREATE TABLE IF NOT EXISTS `retinal_image` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `patient_id` BIGINT NOT NULL COMMENT '患者ID',
  `screening_id` BIGINT DEFAULT NULL COMMENT '关联筛查记录ID',
  `eye_side` TINYINT NOT NULL COMMENT '眼别: 1=左眼, 2=右眼',
  `image_type` TINYINT NOT NULL COMMENT '图像类型: 1=OCT, 2=OCTA, 3=Projection Map',
  `file_path` VARCHAR(500) NOT NULL COMMENT '文件存储路径',
  `file_name` VARCHAR(200) DEFAULT NULL COMMENT '原始文件名',
  `file_size` BIGINT DEFAULT NULL COMMENT '文件大小(bytes)',
  `file_format` VARCHAR(20) DEFAULT NULL COMMENT '文件格式',
  `device_model` VARCHAR(100) DEFAULT NULL COMMENT '设备型号',
  `device_vendor` VARCHAR(100) DEFAULT NULL COMMENT '设备厂商',
  `fov_width` DECIMAL(4,1) DEFAULT NULL COMMENT '视野宽度(mm)',
  `fov_height` DECIMAL(4,1) DEFAULT NULL COMMENT '视野高度(mm)',
  `quality_score` INT DEFAULT NULL COMMENT '图像质量评分',
  `is_qualified` TINYINT DEFAULT 1 COMMENT '图像是否合格: 0=否, 1=是',
  `capture_date` DATE DEFAULT NULL COMMENT '拍摄日期',
  `uploaded_by` BIGINT DEFAULT NULL COMMENT '上传者ID',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_patient` (`patient_id`),
  KEY `idx_screening` (`screening_id`),
  KEY `idx_type` (`image_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 12. 操作日志
CREATE TABLE IF NOT EXISTS `operation_log` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `user_id` BIGINT DEFAULT NULL COMMENT '操作人ID',
  `module` VARCHAR(50) DEFAULT NULL COMMENT '模块',
  `action` VARCHAR(50) DEFAULT NULL COMMENT '操作类型',
  `target_type` VARCHAR(50) DEFAULT NULL COMMENT '操作对象类型',
  `target_id` BIGINT DEFAULT NULL COMMENT '操作对象ID',
  `detail` TEXT DEFAULT NULL COMMENT '操作详情',
  `ip` VARCHAR(50) DEFAULT NULL COMMENT 'IP地址',
  `created_at` DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_time` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 种子数据：默认医院
INSERT INTO `hospital` (`name`, `code`, `address`) VALUES
('示范医院', 'H001', '示范地址')
ON DUPLICATE KEY UPDATE `name` = VALUES(`name`);

-- 种子数据：管理员账号 admin / admin123 (bcrypt hash)
INSERT INTO `sys_user` (`username`, `password`, `real_name`, `role`, `hospital_id`, `status`) VALUES
('admin', '$2a$10$1Yqy2ukPZRJ/uSIOnGpZceyy5r5.UJbybMD/GkKGOdyBpppUT41xC', '系统管理员', 1, 1, 1)
ON DUPLICATE KEY UPDATE `username` = VALUES(`username`);
