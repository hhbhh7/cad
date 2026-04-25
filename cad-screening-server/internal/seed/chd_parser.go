package seed

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// chdRecord 是从单个患者 .txt 文件中解析出的中间数据。
// 字段名对齐 dataset_all/*.txt 里的 key（约 45 个）。
type chdRecord struct {
	PatientID string // 文件名（不含扩展名）

	// 基本信息
	Age    int
	Gender string // "male" / "female"
	Weight *float64
	BMI    *float64
	SBP    *int
	DBP    *int

	// 胸痛位置（8 项，yes/no）
	LeftPrecordial bool
	RightChest     bool
	LeftShoulder   bool
	LeftUpperArm   bool
	Neck           bool
	Back           bool
	Abdominal      bool
	OtherLocation  bool

	// 胸痛性质（6 项）
	Crushing bool
	Dull     bool
	Sore     bool
	Burning  bool
	Stabbing bool
	Pricking bool

	// 胸痛时长 / 诱发 / 缓解
	DurationText   string
	AggravatingTxt string
	RelievingTxt   string

	// 既往病史
	Hypertension       bool
	Diabetes           bool
	Smoking            bool
	CerebralInfarction bool
	HeartFailure       bool

	// 药物
	BetaBlockers     bool
	AceiArb          bool
	Mra              bool
	Diuretics        bool
	Ccb              bool
	Antiplatelet     bool
	Anticoagulant    bool
	Statin           bool
	Insulin          bool
	OralHypoglycemic bool
	Glp1             bool

	// 化验
	WBC        *float64
	ALB        *float64
	TG         *float64
	TC         *float64
	LDLC       *float64
	HDLC       *float64
	Creatinine *float64
	FBG        *float64
	FIB        *float64
	HbA1c      *float64
	Lpa        *float64
	NtProBNP   *float64

	// 心电图
	StChange   string // no/yes/depression/elevation ...
	QWave      bool
	TInversion bool
	HR         *int
	PR         *int
	QRS        *int
	QT         *int
	Rv5        *float64
	Sv1        *float64
	Rv5Sv1     *float64
}

// Split 是 train.txt / test.txt 的一行解析结果，例如
// "negative/nanjing/1006" → Class=negative Center=nanjing PatientID=1006
type splitEntry struct {
	Class     string // "positive" | "negative"
	Center    string // "nanjing" | "liyang" | "chongqing" | "yangzhou"
	PatientID string
}

// parseSplits 读取 train.txt 和 test.txt，合并成 patient_id → splitEntry 的映射。
func parseSplits(codeDir string) (map[string]splitEntry, error) {
	m := map[string]splitEntry{}
	for _, fn := range []string{"train.txt", "test.txt"} {
		path := filepath.Join(codeDir, "datasets", fn)
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("打开 %s: %w", path, err)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			parts := strings.Split(line, "/")
			if len(parts) != 3 {
				continue
			}
			e := splitEntry{Class: parts[0], Center: parts[1], PatientID: parts[2]}
			m[e.PatientID] = e
		}
		f.Close()
	}
	return m, nil
}

// parseTextFile 解析单个患者 .txt 文件为 chdRecord。
func parseTextFile(path string) (*chdRecord, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(data))
	// 格式："Key1: Value1, Key2: Value2, ..."
	// 按 ", " 分隔；不会出现值里含逗号的情况（源数据已保证）
	kv := map[string]string{}
	for _, seg := range strings.Split(text, ", ") {
		idx := strings.Index(seg, ": ")
		if idx < 0 {
			continue
		}
		k := strings.TrimSpace(seg[:idx])
		v := strings.TrimSpace(seg[idx+2:])
		kv[k] = v
	}

	rec := &chdRecord{
		PatientID: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)),
	}

	// 基本信息
	rec.Age = parseIntDefault(kv["Age"], 0)
	rec.Gender = strings.ToLower(kv["Gender"])
	rec.Weight = parseFloatPtr(kv["Weight"])
	rec.BMI = parseFloatPtr(kv["BMI"])
	rec.SBP = parseIntPtr(kv["SBP"])
	rec.DBP = parseIntPtr(kv["DBP"])

	// 胸痛位置
	rec.LeftPrecordial = yesNo(kv["Left Precordial Pain"])
	rec.RightChest = yesNo(kv["Right Chest Pain"])
	rec.LeftShoulder = yesNo(kv["Left Shoulder Pain"])
	rec.LeftUpperArm = yesNo(kv["Left Upper Arm Pain"])
	rec.Neck = yesNo(kv["Neck Pain"])
	rec.Back = yesNo(kv["Back Pain"])
	rec.Abdominal = yesNo(kv["Abdominal Pain"])
	rec.OtherLocation = yesNo(kv["Pain in Other Locations"])

	// 胸痛性质
	rec.Crushing = yesNo(kv["Crushing Pain"])
	rec.Dull = yesNo(kv["Dull Pain"])
	rec.Sore = yesNo(kv["Sore Pain"])
	rec.Burning = yesNo(kv["Burning Pain"])
	rec.Stabbing = yesNo(kv["Stabbing Pain"])
	rec.Pricking = yesNo(kv["Pricking Pain"])

	rec.DurationText = kv["Duration of chest pain"]
	rec.AggravatingTxt = kv["Chest Pain Aggravating Factors"]
	rec.RelievingTxt = kv["Chest Pain Relieving Factors"]

	// 既往病史
	rec.Hypertension = yesNo(kv["Hypertension"])
	rec.Diabetes = yesNo(kv["Diabetes"])
	rec.Smoking = yesNo(kv["Smoking"])
	rec.CerebralInfarction = yesNo(kv["Cerebral Infarction"])
	rec.HeartFailure = yesNo(kv["Heart Failure"])

	// 药物
	rec.BetaBlockers = yesNo(kv["Beta-Blockers"])
	rec.AceiArb = yesNo(kv["Angiotensin-Converting Enzyme Inhibitors or II Receptor Blockers"])
	rec.Mra = yesNo(kv["Mineralocorticoid Receptor Antagonists"])
	rec.Diuretics = yesNo(kv["Diuretics"])
	rec.Ccb = yesNo(kv["Calcium Channel Blockers"])
	rec.Antiplatelet = yesNo(kv["Antiplatelet Drugs"])
	rec.Anticoagulant = yesNo(kv["Anticoagulant Drugs"])
	rec.Statin = yesNo(kv["Statins/Ezetimibe"])
	rec.Insulin = yesNo(kv["Insulin and Its Analogues"])
	rec.OralHypoglycemic = yesNo(kv["Oral Hypoglycemic Drugs"])
	rec.Glp1 = yesNo(kv["Glucagon-Like Peptide-1"])

	// 化验
	rec.WBC = parseFloatPtr(kv["WBC"])
	rec.ALB = parseFloatPtr(kv["Albumin"])
	rec.TG = parseFloatPtr(kv["Triglycerides"])
	rec.TC = parseFloatPtr(kv["Total Cholesterol"])
	rec.LDLC = parseFloatPtr(kv["LDL-C"])
	rec.HDLC = parseFloatPtr(kv["HDL-C"])
	rec.Creatinine = parseFloatPtr(kv["Creatinine"])
	rec.FBG = parseFloatPtr(kv["Fasting Blood Glucose"])
	rec.FIB = parseFloatPtr(kv["Fibrinogen"])
	rec.HbA1c = parseFloatPtr(kv["Hemoglobin A1c"])
	rec.Lpa = parseFloatPtr(kv["Lipoprotein (a)"])
	rec.NtProBNP = parseFloatPtr(kv["Nt-proBNP"])

	// 心电图
	rec.StChange = strings.ToLower(kv["ST Segment Changes"])
	rec.QWave = yesNo(kv["Pathological Q Waves"])
	rec.TInversion = yesNo(kv["T Wave Inversion"])
	rec.HR = parseIntPtr(kv["Heart Rate"])
	rec.PR = parseIntPtr(kv["P-R Interval"])
	rec.QRS = parseIntPtr(kv["QRS Duration"])
	rec.QT = parseIntPtr(kv["Q-T Interval"])
	rec.Rv5 = parseFloatPtr(kv["Rv5"])
	rec.Sv1 = parseFloatPtr(kv["Sv1"])
	rec.Rv5Sv1 = parseFloatPtr(kv["Rv5+Sv1"])

	return rec, nil
}

// ── 工具：yes/no → bool（容忍 "None"、空串） ────────────
func yesNo(s string) bool {
	return strings.EqualFold(strings.TrimSpace(s), "yes")
}

// parseFloatPtr 从 "6.78 *10^9/L" 这样的字符串里抽第一个浮点数。
var firstFloatRe = regexp.MustCompile(`-?\d+(\.\d+)?`)

func parseFloatPtr(s string) *float64 {
	if s == "" {
		return nil
	}
	m := firstFloatRe.FindString(s)
	if m == "" {
		return nil
	}
	v, err := strconv.ParseFloat(m, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseIntPtr(s string) *int {
	f := parseFloatPtr(s)
	if f == nil {
		return nil
	}
	i := int(*f)
	return &i
}

func parseIntDefault(s string, def int) int {
	if p := parseIntPtr(s); p != nil {
		return *p
	}
	return def
}

// mapDuration 把 "Duration of chest pain" 文本映射回 0-4。
func mapDuration(s string) int8 {
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case s == "none", s == "":
		return 0
	case strings.Contains(s, "less than one minute"):
		return 1
	case strings.Contains(s, "one to fifteen"):
		return 2
	case strings.Contains(s, "fifteen to thirty"):
		return 3
	case strings.Contains(s, "more than thirty"):
		return 4
	}
	return 0
}

// mapAggravating 胸痛诱发因素 → 0-3
func mapAggravating(s string) int8 {
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case s == "none", s == "":
		return 0
	case s == "no":
		return 1
	case strings.Contains(s, "during activity"):
		return 2
	case strings.Contains(s, "after activity"):
		return 3
	}
	return 0
}

// mapRelieving 胸痛缓解因素 → 0-4
func mapRelieving(s string) int8 {
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case s == "none", s == "":
		return 0
	case strings.Contains(s, "no apparent trigger"):
		return 1
	case strings.Contains(s, "within one minute"):
		return 2
	case strings.Contains(s, "within one to fifteen"):
		return 3
	case strings.Contains(s, "more than fifteen"):
		return 4
	}
	return 0
}

// mapStChange "no" → 0，其他文本尽力识别
func mapStChange(s string) int8 {
	s = strings.TrimSpace(strings.ToLower(s))
	switch {
	case strings.Contains(s, "depress"):
		return 1
	case strings.Contains(s, "eleva"):
		return 2
	}
	return 0
}
