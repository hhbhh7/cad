package seed

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"cad-screening/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 约定：
//  - 种子患者的 patient_no 前缀为 "SEED-"，方便 -reset 一键清理
//  - 种子筛查的 screening_no 前缀为 "SEED-S-"
//  - 种子图像复制到 uploads/seed/，URL 为 /static/seed/<filename>

const (
	seedPatientPrefix   = "SEED-"
	seedScreeningPrefix = "SEED-S-"
	seedImageSubdir     = "seed"
)

// ImportOptions 控制本次导入的行为。
type ImportOptions struct {
	SourceDir  string // CHD 数据集 code 目录
	UploadDir  string // 后端 uploads 目录
	MaxCount   int    // 最多导入的患者数；<=0 表示全部
	WithImages bool   // 是否复制图像
	Reset      bool   // 导入前清空已有种子
	DryRun     bool   // 只解析不写库
}

// ImportResult 汇总导入统计。
type ImportResult struct {
	Patients   int
	Screenings int
	Images     int
	Skipped    int
	Failed     int
	Elapsed    time.Duration
}

// ImportCHDDataset 是主入口。
func ImportCHDDataset(gdb *gorm.DB, opt ImportOptions) (*ImportResult, error) {
	start := time.Now()
	result := &ImportResult{}

	// 0. 可选：清空已有种子
	if opt.Reset && !opt.DryRun {
		if err := resetSeedData(gdb, opt.UploadDir); err != nil {
			return nil, fmt.Errorf("清理旧种子失败: %w", err)
		}
	}

	// 1. 读取 splits：patient_id → (class, center)
	splits, err := parseSplits(opt.SourceDir)
	if err != nil {
		return nil, err
	}
	log.Printf("读取到 %d 个患者的 class/center 映射", len(splits))

	// 2. 准备医院与种子医生
	hospitalMap, err := ensureSeedHospitals(gdb, splits, opt.DryRun)
	if err != nil {
		return nil, fmt.Errorf("准备医院失败: %w", err)
	}
	doctorID, err := ensureSeedDoctor(gdb, hospitalMap, opt.DryRun)
	if err != nil {
		return nil, fmt.Errorf("准备种子医生失败: %w", err)
	}
	log.Printf("种子医生 ID = %d", doctorID)

	// 3. 遍历 dataset_all
	txtDir := filepath.Join(opt.SourceDir, "datasets", "dataset_all")
	entries, err := os.ReadDir(txtDir)
	if err != nil {
		return nil, err
	}
	// 排序：用 patient_id 数字顺序，结果可复现
	sort.Slice(entries, func(i, j int) bool {
		a, _ := strconv.Atoi(strings.TrimSuffix(entries[i].Name(), ".txt"))
		b, _ := strconv.Atoi(strings.TrimSuffix(entries[j].Name(), ".txt"))
		return a < b
	})

	// 4. 确保 uploads/seed 目录存在
	seedUploadDir := filepath.Join(opt.UploadDir, seedImageSubdir)
	if opt.WithImages && !opt.DryRun {
		if err := os.MkdirAll(seedUploadDir, 0755); err != nil {
			return nil, fmt.Errorf("创建 uploads/seed: %w", err)
		}
	}

	for _, e := range entries {
		if result.Patients >= opt.MaxCount && opt.MaxCount > 0 {
			break
		}
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		rec, err := parseTextFile(filepath.Join(txtDir, e.Name()))
		if err != nil {
			log.Printf("[warn] 解析 %s 失败: %v", e.Name(), err)
			result.Failed++
			continue
		}
		split, ok := splits[rec.PatientID]
		if !ok {
			// 没有 class/center 映射：无法找到图像与医院归属，跳过
			result.Skipped++
			continue
		}

		imgs, err := importOne(gdb, opt, rec, split, hospitalMap, doctorID, seedUploadDir)
		if err != nil {
			log.Printf("[error] 导入患者 %s 失败: %v", rec.PatientID, err)
			result.Failed++
			continue
		}
		result.Patients++
		result.Screenings++
		result.Images += imgs
		if result.Patients%10 == 0 {
			log.Printf("进度: 已导入 %d 个患者（图像 %d 张）", result.Patients, result.Images)
		}
	}

	result.Elapsed = time.Since(start)
	return result, nil
}

// ─────────────────────────────────────────────────────────────────
// 单个患者的导入逻辑：在一个事务里创建所有关联记录
// ─────────────────────────────────────────────────────────────────

func importOne(
	gdb *gorm.DB,
	opt ImportOptions,
	rec *chdRecord,
	split splitEntry,
	hospitalMap map[string]int64,
	doctorID int64,
	seedUploadDir string,
) (int, error) {
	hospID, ok := hospitalMap[split.Center]
	if !ok {
		return 0, fmt.Errorf("找不到医院 %s 的 ID", split.Center)
	}

	// 确定性随机源：同一 patient_id 每次生成的姓名/出生日期都一样
	seedInt, _ := strconv.ParseInt(rec.PatientID, 10, 64)
	rng := rand.New(rand.NewSource(seedInt))

	// 生成匿名姓名与出生日期（根据 age 反推）
	name := fakeName(rng)
	birthDate := fakeBirthDate(rec.Age, rng)

	patientNo := seedPatientPrefix + rec.PatientID
	screeningNo := seedScreeningPrefix + rec.PatientID

	// 跳过已存在
	var existing model.Patient
	if err := gdb.Where("patient_no = ?", patientNo).First(&existing).Error; err == nil {
		return 0, nil
	}

	if opt.DryRun {
		return 0, nil
	}

	var imagesCreated int
	err := gdb.Transaction(func(tx *gorm.DB) error {
		gender := int8(0)
		if rec.Gender == "male" {
			gender = 1
		}

		p := &model.Patient{
			PatientNo:  patientNo,
			Name:       &name,
			Gender:     gender,
			BirthDate:  &birthDate,
			Weight:     rec.Weight,
			HospitalID: &hospID,
			CreatedBy:  &doctorID,
		}
		// 体重存在但身高未知：用 BMI 反算一个合理身高
		if rec.Weight != nil && rec.BMI != nil && *rec.BMI > 0 {
			// h(m) = sqrt(weight / bmi) → cm
			heightM := (*rec.Weight / *rec.BMI)
			if heightM > 0 {
				// 纠偏：sqrt(weight(kg)/bmi(kg/m²)) = h(m)
				h := sqrtF(*rec.Weight / *rec.BMI)
				hCm := h * 100
				// 合理范围 130-210 cm
				if hCm >= 130 && hCm <= 210 {
					p.Height = &hCm
				}
				_ = heightM
			}
		}
		if err := tx.Create(p).Error; err != nil {
			return fmt.Errorf("创建 patient: %w", err)
		}

		// 既往病史
		mh := &model.MedicalHistory{
			PatientID:          p.ID,
			Hypertension:       boolToI8(rec.Hypertension),
			DiabetesMellitus:   boolToI8(rec.Diabetes),
			Smoking:            boolToI8(rec.Smoking),
			CerebralInfarction: boolToI8(rec.CerebralInfarction),
			HeartFailure:       boolToI8(rec.HeartFailure),
		}
		if err := tx.Create(mh).Error; err != nil {
			return fmt.Errorf("创建 medical_history: %w", err)
		}

		// 用药
		med := &model.Medication{
			PatientID:        p.ID,
			BetaBlockers:     boolToI8(rec.BetaBlockers),
			AceiOrArb:        boolToI8(rec.AceiArb),
			Mra:              boolToI8(rec.Mra),
			Diuretics:        boolToI8(rec.Diuretics),
			Ccb:              boolToI8(rec.Ccb),
			Antiplatelet:     boolToI8(rec.Antiplatelet),
			Anticoagulant:    boolToI8(rec.Anticoagulant),
			Statin:           boolToI8(rec.Statin),
			Insulin:          boolToI8(rec.Insulin),
			OralHypoglycemic: boolToI8(rec.OralHypoglycemic),
			Glp1:             boolToI8(rec.Glp1),
		}
		if err := tx.Create(med).Error; err != nil {
			return fmt.Errorf("创建 medication: %w", err)
		}

		// 筛查记录（status=1 资料已完善）
		screeningDate := time.Now().AddDate(0, 0, -rng.Intn(30)) // 过去 30 天内随机
		// 数据集金标准：positive=1 (有CAD), negative=0 (无CAD)
		var groundTruth int8
		if split.Class == "positive" {
			groundTruth = 1
		}
		groundSource := "chd_dataset"
		sc := &model.ScreeningRecord{
			ScreeningNo:   screeningNo,
			PatientID:     p.ID,
			DoctorID:      &doctorID,
			HospitalID:    &hospID,
			Status:        1,
			ScreeningDate: &screeningDate,
			GroundTruth:   &groundTruth,
			GroundSource:  &groundSource,
		}
		if err := tx.Create(sc).Error; err != nil {
			return fmt.Errorf("创建 screening: %w", err)
		}

		// 胸痛
		cp := &model.ChestPain{
			PatientID:         p.ID,
			ScreeningID:       &sc.ID,
			LeftPrecordial:    boolToI8(rec.LeftPrecordial),
			RightChest:        boolToI8(rec.RightChest),
			LeftShoulder:      boolToI8(rec.LeftShoulder),
			LeftUpperArm:      boolToI8(rec.LeftUpperArm),
			Neck:              boolToI8(rec.Neck),
			Back:              boolToI8(rec.Back),
			Abdominal:         boolToI8(rec.Abdominal),
			OtherLocation:     boolToI8(rec.OtherLocation),
			CrushingPain:      boolToI8(rec.Crushing),
			DullPain:          boolToI8(rec.Dull),
			SorePain:          boolToI8(rec.Sore),
			BurningPain:       boolToI8(rec.Burning),
			StabbingPain:      boolToI8(rec.Stabbing),
			PrickingPain:      boolToI8(rec.Pricking),
			Duration:          mapDuration(rec.DurationText),
			AggravatingFactor: mapAggravating(rec.AggravatingTxt),
			RelievingFactor:   mapRelieving(rec.RelievingTxt),
		}
		if err := tx.Create(cp).Error; err != nil {
			return fmt.Errorf("创建 chest_pain: %w", err)
		}

		// 化验
		lab := &model.LabExamination{
			PatientID:   p.ID,
			ScreeningID: &sc.ID,
			Wbc:         rec.WBC,
			Alb:         rec.ALB,
			Tc:          rec.TC,
			Tg:          rec.TG,
			LdlC:        rec.LDLC,
			HdlC:        rec.HDLC,
			Creatinine:  rec.Creatinine,
			Fbg:         rec.FBG,
			SBP:         rec.SBP,
			DBP:         rec.DBP,
			TestDate:    &screeningDate,
		}
		if err := tx.Create(lab).Error; err != nil {
			return fmt.Errorf("创建 lab_test: %w", err)
		}

		// 心电图
		ecg := &model.EcgRecord{
			PatientID:       p.ID,
			ScreeningID:     &sc.ID,
			Hr:              rec.HR,
			PrInterval:      rec.PR,
			QrsDuration:     rec.QRS,
			QtInterval:      rec.QT,
			Rv5:             rec.Rv5,
			Sv1:             rec.Sv1,
			Rv5Sv1:          rec.Rv5Sv1,
			StSegmentChange: mapStChange(rec.StChange),
			PathologicQWave: boolToI8(rec.QWave),
			TWaveInversion:  boolToI8(rec.TInversion),
			EcgDate:         &screeningDate,
		}
		if err := tx.Create(ecg).Error; err != nil {
			return fmt.Errorf("创建 ecg_record: %w", err)
		}

		// 图像
		if opt.WithImages {
			n, err := copyAndCreateImages(tx, opt.SourceDir, seedUploadDir, split, p.ID, sc.ID, doctorID)
			if err != nil {
				return fmt.Errorf("复制图像: %w", err)
			}
			imagesCreated = n
		}

		return nil
	})
	if err != nil {
		return 0, err
	}
	return imagesCreated, nil
}

// copyAndCreateImages 扫描 OCT/OCTA/投影三套数据，找到该患者的 OD/OS 图像，
// 复制到 uploads/seed/ 并创建 RetinalImage 记录。
func copyAndCreateImages(
	tx *gorm.DB,
	sourceDir, seedUploadDir string,
	split splitEntry, patientID, screeningID, uploaderID int64,
) (int, error) {
	type imgPlan struct {
		subdir    string // OCT_Center / OCTA_Center / data_proj
		imageType int8   // 1=OCT 2=OCTA 3=Projection
	}
	plans := []imgPlan{
		{"OCT_Center", 1},
		{"OCTA_Center", 2},
		{"data_proj", 3},
	}
	eyes := []struct {
		filename string
		eyeSide  int8
	}{
		{"OD.bmp", 2}, // OD = 右眼
		{"OS.bmp", 1}, // OS = 左眼
	}

	created := 0
	for _, p := range plans {
		patientDir := filepath.Join(sourceDir, "data", p.subdir, split.Class, split.Center, split.PatientID)
		for _, eye := range eyes {
			src := filepath.Join(patientDir, eye.filename)
			info, err := os.Stat(src)
			if err != nil {
				if os.Getenv("SEED_VERBOSE") == "1" {
					log.Printf("[image] 跳过: %s (%v)", src, err)
				}
				continue // 该模态/眼别缺失，跳过
			}

			ext := filepath.Ext(src)
			dstName := uuid.New().String() + ext
			dst := filepath.Join(seedUploadDir, dstName)
			if err := copyFile(src, dst); err != nil {
				return created, err
			}
			filePath := "/static/" + seedImageSubdir + "/" + dstName
			origName := eye.filename
			size := info.Size()
			format := strings.TrimPrefix(strings.ToLower(ext), ".")

			ri := &model.RetinalImage{
				PatientID:   patientID,
				ScreeningID: &screeningID,
				EyeSide:     eye.eyeSide,
				ImageType:   p.imageType,
				FilePath:    filePath,
				FileName:    &origName,
				FileSize:    &size,
				FileFormat:  &format,
				IsQualified: 1,
				UploadedBy:  &uploaderID,
			}
			if err := tx.Create(ri).Error; err != nil {
				return created, err
			}
			created++
		}
	}
	return created, nil
}

// ─────────────────────────────────────────────────────────────────
// 医院 / 用户准备
// ─────────────────────────────────────────────────────────────────

var centerNameMap = map[string]string{
	"chongqing": "重庆中心医院",
	"liyang":    "溧阳中心医院",
	"nanjing":   "南京中心医院",
	"yangzhou":  "扬州中心医院",
}

// ensureSeedHospitals 遍历 splits 里的 center，创建缺失的医院记录。
// 返回 center → hospital_id 的映射。
func ensureSeedHospitals(gdb *gorm.DB, splits map[string]splitEntry, dryRun bool) (map[string]int64, error) {
	centers := map[string]struct{}{}
	for _, s := range splits {
		centers[s.Center] = struct{}{}
	}
	result := map[string]int64{}
	for c := range centers {
		code := "SEED-" + c
		var h model.Hospital
		err := gdb.Where("code = ?", code).First(&h).Error
		if err == nil {
			result[c] = h.ID
			continue
		}
		name, ok := centerNameMap[c]
		if !ok {
			name = c + " 医院"
		}
		if dryRun {
			result[c] = 0
			continue
		}
		codeP := code
		h = model.Hospital{Name: name, Code: &codeP}
		if err := gdb.Create(&h).Error; err != nil {
			return nil, err
		}
		log.Printf("新建医院: %s (code=%s id=%d)", name, code, h.ID)
		result[c] = h.ID
	}
	return result, nil
}

// ensureSeedDoctor 创建一个种子用的医生账号，作为所有种子筛查的 doctor_id。
func ensureSeedDoctor(gdb *gorm.DB, hospitalMap map[string]int64, dryRun bool) (int64, error) {
	var u model.User
	if err := gdb.Where("username = ?", "seed_doctor").First(&u).Error; err == nil {
		return u.ID, nil
	}
	// 选一个医院作为归属
	var hospID int64
	for _, id := range hospitalMap {
		if id > 0 {
			hospID = id
			break
		}
	}
	if dryRun {
		return 0, nil
	}
	// 密码随便（这是种子医生，不应登录）
	hash := "$2a$10$NotUsedNotUsedNotUsedNotUsedNotUsedNotUsedNotUsedNotUsedNotUs"
	realName := "种子数据医生"
	u = model.User{
		Username:   "seed_doctor",
		Password:   hash,
		RealName:   &realName,
		Role:       2,
		HospitalID: &hospID,
		Status:     1,
	}
	if err := gdb.Create(&u).Error; err != nil {
		return 0, err
	}
	log.Printf("新建种子医生: id=%d", u.ID)
	return u.ID, nil
}

// resetSeedData 删除所有以 SEED- 开头的患者及其关联数据。
func resetSeedData(gdb *gorm.DB, uploadDir string) error {
	var pids []int64
	if err := gdb.Model(&model.Patient{}).
		Where("patient_no LIKE ?", seedPatientPrefix+"%").
		Pluck("id", &pids).Error; err != nil {
		return err
	}
	if len(pids) == 0 {
		log.Printf("未发现旧种子数据")
		return nil
	}
	log.Printf("清理旧种子：%d 个患者", len(pids))

	// 删磁盘上的 seed 图像（记录删除前先读路径）
	var paths []string
	_ = gdb.Model(&model.RetinalImage{}).
		Where("patient_id IN ?", pids).
		Pluck("file_path", &paths).Error
	for _, p := range paths {
		if strings.Contains(p, "/"+seedImageSubdir+"/") {
			local := filepath.Join(uploadDir, seedImageSubdir, filepath.Base(p))
			_ = os.Remove(local)
		}
	}

	return gdb.Transaction(func(tx *gorm.DB) error {
		// 先删筛查及其关联（chest_pain / lab_test / ecg_record / retinal_image / screening_detail_snapshot）
		var sids []int64
		if err := tx.Model(&model.ScreeningRecord{}).
			Where("patient_id IN ?", pids).
			Pluck("id", &sids).Error; err != nil {
			return err
		}
		if len(sids) > 0 {
			_ = tx.Where("screening_id IN ?", sids).Delete(&model.ChestPain{}).Error
			_ = tx.Where("screening_id IN ?", sids).Delete(&model.LabExamination{}).Error
			_ = tx.Where("screening_id IN ?", sids).Delete(&model.EcgRecord{}).Error
			_ = tx.Where("screening_id IN ?", sids).Delete(&model.RetinalImage{}).Error
			_ = tx.Where("screening_id IN ?", sids).Delete(&model.ScreeningDetailSnapshot{}).Error
		}
		_ = tx.Where("patient_id IN ?", pids).Delete(&model.ScreeningRecord{}).Error
		_ = tx.Where("patient_id IN ?", pids).Delete(&model.MedicalHistory{}).Error
		_ = tx.Where("patient_id IN ?", pids).Delete(&model.Medication{}).Error
		// 兜底：同 patient_id 没挂筛查的图像也清掉
		_ = tx.Where("patient_id IN ?", pids).Delete(&model.RetinalImage{}).Error
		return tx.Where("id IN ?", pids).Delete(&model.Patient{}).Error
	})
}

// ─────────────────────────────────────────────────────────────────
// 小工具
// ─────────────────────────────────────────────────────────────────

func boolToI8(b bool) int8 {
	if b {
		return 1
	}
	return 0
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// fakeName 生成"张*" "李*" 之类的脱敏中文名，只用于演示
var (
	surnames = []string{"张", "王", "李", "赵", "刘", "陈", "杨", "黄", "周", "吴",
		"徐", "孙", "马", "朱", "胡", "林", "郭", "何", "高", "罗"}
	givenChars = []string{"伟", "芳", "娜", "敏", "静", "丽", "强", "磊", "军", "洋",
		"勇", "艳", "杰", "娟", "涛", "明", "超", "秀英", "霞", "平"}
)

func fakeName(rng *rand.Rand) string {
	s := surnames[rng.Intn(len(surnames))]
	g := givenChars[rng.Intn(len(givenChars))]
	return s + g
}

// fakeBirthDate 根据 age 反推一个在该年龄段内的出生日期
func fakeBirthDate(age int, rng *rand.Rand) time.Time {
	if age <= 0 {
		age = 60
	}
	now := time.Now()
	// 基准：今年此日 - age 年
	base := time.Date(now.Year()-age, now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	// 前后随机 0-364 天，确保不超过今天
	offset := rng.Intn(365)
	d := base.AddDate(0, 0, -offset)
	if d.After(now) {
		d = base
	}
	return d
}

// 极简 sqrt，避免引入 math 只为了一处使用；精度已足够推导身高
func sqrtF(x float64) float64 {
	if x <= 0 {
		return 0
	}
	z := x / 2
	for i := 0; i < 30; i++ {
		z = (z + x/z) / 2
	}
	return z
}
