"""
CHD模型数据预处理：将Go后端发来的临床数据和图像URL转换为模型输入。
"""
import io
import logging
from typing import Any, Dict, Optional

import requests
import torch
from PIL import Image
from torchvision import transforms

logger = logging.getLogger(__name__)

# ── Min-Max 归一化参数（从训练集 data_wo_norm.xlsx 提取）──────────────────
NORM_PARAMS = {
    "age":       (25,   83),
    "bmi":       (16.9, 50.0),
    "weight":    (21.0, 120.0),
    "sbp":       (82,   195),
    "dbp":       (50,   168),
    "wbc":       (2.55, 14.54),
    "alb":       (3.06, 71.3),
    "tg":        (0.36, 15.07),
    "tc":        (1.43, 9.25),
    "ldl_c":     (0.65, 7.29),
    "hdl_c":     (0.55, 2.59),
    "creatinine":(39.0, 393.8),
    "fbg":       (2.31, 16.97),
    "hr":        (43,   185),
    "pr_interval":(0,   272),
    "qrs_duration":(48, 177),
    "qt_interval":(117, 549),
    "rv5":       (0.03, 3.8),
    "sv1":       (0.0,  3.661),
    "rv5_sv1":   (0.46, 6.51),
}

# Go后端字段名 → 归一化参数key的映射
_CLINICAL_TO_NORM_KEY = {
    "age": "age", "bmi": "bmi", "weight": "weight",
    "sbp": "sbp", "dbp": "dbp",
    "wbc": "wbc", "alb": "alb", "tg": "tg", "tc": "tc",
    "ldl_c": "ldl_c", "hdl_c": "hdl_c",
    "creatinine": "creatinine", "fbg": "fbg",
    "hr": "hr",
    "pr_interval": "pr_interval",
    "qrs_duration": "qrs_duration",
    "qt_interval": "qt_interval",
    "rv5": "rv5", "sv1": "sv1", "rv5_sv1": "rv5_sv1",
}

# 连续特征在103维向量中的顺序
_CONTINUOUS_KEYS = [
    "age", "bmi", "weight", "sbp", "dbp",
    "wbc", "alb", "tg", "tc", "ldl_c", "hdl_c", "creatinine", "fbg",
    "hr", "pr_interval", "qrs_duration", "qt_interval",
    "rv5", "sv1", "rv5_sv1",
]

# 图像预处理（推理模式，不做数据增强）
_IMG_TRANSFORM = transforms.Compose([
    transforms.Resize((400, 400)),
    transforms.ToTensor(),
])


def _safe_get(data: Dict[str, Any], key: str, default=None):
    v = data.get(key, default)
    return v if v is not None else default


def _normalize(value, param_key: str) -> float:
    if value is None:
        return 0.5
    vmin, vmax = NORM_PARAMS[param_key]
    if vmax == vmin:
        return 0.0
    return (float(value) - vmin) / (vmax - vmin)


def build_numerical_features(clinical_data: Dict[str, Any]) -> torch.Tensor:
    """将Go后端发来的clinical_data转换为103维特征向量。"""
    features = []

    # 1) 连续特征 (20维)
    for key in _CONTINUOUS_KEYS:
        norm_key = _CLINICAL_TO_NORM_KEY[key]
        val = _safe_get(clinical_data, key)
        features.append(_normalize(val, norm_key))

    # 2) gender → female, male (2维)
    gender = _safe_get(clinical_data, "gender", 0)
    features.extend([1 if int(gender) == 0 else 0,   # female
                     1 if int(gender) == 1 else 0])   # male

    # 3) 既往病史 (各2维: no, yes)
    _binary_map = {
        "hypertension":       "hypertension",
        "diabetes_mellitus":  "diabetes_mellitus",
        "smoking":            "smoking",
        "cerebral_infarction":"cerebral_infarction",
        "heart_failure":      "heart_failure",
    }
    for src_key, _ in _binary_map.items():
        val = int(_safe_get(clinical_data, src_key, 0))
        features.extend([1 if val == 0 else 0, 1 if val == 1 else 0])

    # 4) 疼痛部位 position1-8 (16维)
    _position_keys = [
        "left_precordial", "right_chest", "left_shoulder", "left_upper_arm",
        "neck", "back", "abdominal", "other_location",
    ]
    for key in _position_keys:
        val = int(_safe_get(clinical_data, key, 0))
        features.extend([1 if val == 0 else 0, 1 if val == 1 else 0])

    # 5) 疼痛性质 type1-6 (12维)
    _pain_type_keys = [
        "crushing_pain", "dull_pain", "sore_pain",
        "burning_pain", "stabbing_pain", "pricking_pain",
    ]
    for key in _pain_type_keys:
        val = int(_safe_get(clinical_data, key, 0))
        features.extend([1 if val == 0 else 0, 1 if val == 1 else 0])

    # 6) duration → time_0~4 (5维)
    duration = int(_safe_get(clinical_data, "duration", 0))
    for i in range(5):
        features.append(1 if duration == i else 0)

    # 7) aggravating_factor → afactor_0~3 (4维)
    afactor = int(_safe_get(clinical_data, "aggravating_factor", 0))
    for i in range(4):
        features.append(1 if afactor == i else 0)

    # 8) relieving_factor → mfactor_0~4 (5维)
    rfactor = int(_safe_get(clinical_data, "relieving_factor", 0))
    for i in range(5):
        features.append(1 if rfactor == i else 0)

    # 9) ST段改变 → Stchange_de, Stchange_in, Stchange_no (3维)
    st = int(_safe_get(clinical_data, "st_segment_change", 0))
    # Go后端: 0=无, 1=压低, 2=抬高 → 训练数据: de=压低, in=抬高, no=无
    features.extend([
        1 if st == 1 else 0,  # de (压低)
        1 if st == 2 else 0,  # in (抬高)
        1 if st == 0 else 0,  # no
    ])

    # 10) 病理性Q波 (2维)
    pqw = int(_safe_get(clinical_data, "pathologic_q_wave", 0))
    features.extend([1 if pqw == 0 else 0, 1 if pqw == 1 else 0])

    # 11) T波倒置 (2维)
    twi = int(_safe_get(clinical_data, "t_wave_inversion", 0))
    features.extend([1 if twi == 0 else 0, 1 if twi == 1 else 0])

    # 12) 11种药物 (22维)
    _med_keys = [
        "beta_blockers", "acei_or_arb", "mra", "diuretics", "ccb",
        "antiplatelet", "anticoagulant", "statin", "insulin",
        "oral_hypoglycemic", "glp1",
    ]
    for key in _med_keys:
        val = int(_safe_get(clinical_data, key, 0))
        features.extend([1 if val == 0 else 0, 1 if val == 1 else 0])

    assert len(features) == 103, f"特征数={len(features)}, 期望103"
    return torch.tensor([features], dtype=torch.float32)


def build_clinical_text(clinical_data: Dict[str, Any]) -> str:
    """根据临床数据生成英文结构化文本（与text_generation.py模板一致）。"""
    def _yes_no(val):
        return "yes" if int(_safe_get(clinical_data, val, 0)) == 1 else "no"

    def _yn(v):
        return "yes" if int(v) == 1 else "no"

    age = _safe_get(clinical_data, "age", 0) or 0
    gender = "male" if int(_safe_get(clinical_data, "gender", 0)) == 1 else "female"
    weight = _safe_get(clinical_data, "weight", 0) or 0
    bmi = _safe_get(clinical_data, "bmi", 0) or 0
    sbp = _safe_get(clinical_data, "sbp", 0) or 0
    dbp = _safe_get(clinical_data, "dbp", 0) or 0

    parts = [
        f"Age: {age}, Gender: {gender}, Weight: {weight} kg, BMI: {bmi}, "
        f"SBP: {sbp} mmHg, DBP: {dbp} mmHg,",
    ]

    # 疼痛部位
    pos_keys = ["left_precordial", "right_chest", "left_shoulder", "left_upper_arm",
                "neck", "back", "abdominal", "other_location"]
    pos_names = ["Left Precordial Pain", "Right Chest Pain", "Left Shoulder Pain",
                 "Left Upper Arm Pain", "Neck Pain", "Back Pain",
                 "Abdominal Pain", "Pain in Other Locations"]
    pain_loc = ", ".join(f"{n}: {_yes_no(k)}" for n, k in zip(pos_names, pos_keys))
    parts.append(f" {pain_loc},")

    # 疼痛性质
    type_keys = ["crushing_pain", "dull_pain", "sore_pain",
                 "burning_pain", "stabbing_pain", "pricking_pain"]
    type_names = ["Crushing Pain", "Dull Pain", "Sore Pain",
                  "Burning Pain", "Stabbing Pain", "Pricking Pain"]
    pain_type = ", ".join(f"{n}: {_yes_no(k)}" for n, k in zip(type_names, type_keys))
    parts.append(f" {pain_type},")

    # 持续时间
    duration = int(_safe_get(clinical_data, "duration", 0))
    time_map = {0: "None", 1: "Less than one minute", 2: "one to fifteen minutes",
                3: "fifteen to thirty minutes", 4: "more than thirty minutes"}
    parts.append(f" Duration of chest pain: {time_map.get(duration, 'None')},")

    # 诱发因素
    afactor = int(_safe_get(clinical_data, "aggravating_factor", 0))
    afactor_map = {0: "None", 1: "no", 2: "During Activity", 3: "After Activity"}
    parts.append(f" Chest Pain Aggravating Factors: {afactor_map.get(afactor, 'None')},")

    # 缓解因素
    rfactor = int(_safe_get(clinical_data, "relieving_factor", 0))
    rfactor_map = {
        0: "None",
        1: "no apparent trigger",
        2: "relief within one minute after nitroglycerin or quick-acting coronary pills",
        3: "relief within one to fifteen minutes after nitroglycerin or quick-acting coronary pills",
        4: "relief after more than fifteen minutes after nitroglycerin or quick-acting coronary pills",
    }
    parts.append(f" Chest Pain Relieving Factors: {rfactor_map.get(rfactor, 'None')},")

    # 既往病史
    parts.append(
        f" Hypertension: {_yes_no('hypertension')}, "
        f"Diabetes: {_yes_no('diabetes_mellitus')}, "
        f"Smoking: {_yes_no('smoking')}, "
        f"Cerebral Infarction: {_yes_no('cerebral_infarction')}, "
        f"Heart Failure: {_yes_no('heart_failure')},"
    )

    # 药物
    med_keys = ["beta_blockers", "acei_or_arb", "mra", "diuretics", "ccb",
                "antiplatelet", "anticoagulant", "statin", "insulin",
                "oral_hypoglycemic", "glp1"]
    med_names = [
        "Beta-Blockers",
        "Angiotensin-Converting Enzyme Inhibitors or II Receptor Blockers",
        "Mineralocorticoid Receptor Antagonists", "Diuretics",
        "Calcium Channel Blockers", "Antiplatelet Drugs",
        "Anticoagulant Drugs", "Statins/Ezetimibe",
        "Insulin and Its Analogues", "Oral Hypoglycemic Drugs",
        "Glucagon-Like Peptide-1",
    ]
    meds = ", ".join(f"{n}: {_yes_no(k)}" for n, k in zip(med_names, med_keys))
    parts.append(f" {meds},")

    # 血液检查
    parts.append(
        f" WBC: {_safe_get(clinical_data, 'wbc', 0)} *10^9/L, "
        f"Albumin: {_safe_get(clinical_data, 'alb', 0)} g/L, "
        f"Triglycerides: {_safe_get(clinical_data, 'tg', 0)} mmol/L, "
        f"Total Cholesterol: {_safe_get(clinical_data, 'tc', 0)} mmol/L, "
        f"LDL-C: {_safe_get(clinical_data, 'ldl_c', 0)} mmol/L, "
        f"HDL-C: {_safe_get(clinical_data, 'hdl_c', 0)} mmol/L, "
        f"Creatinine: {_safe_get(clinical_data, 'creatinine', 0)} \u03bcmol/L, "
        f"Fasting Blood Glucose: {_safe_get(clinical_data, 'fbg', 0)} mmol/L,"
    )

    # 心电图
    st = int(_safe_get(clinical_data, "st_segment_change", 0))
    st_text = {0: "no", 1: "depression", 2: "elevation"}.get(st, "no")
    parts.append(
        f" ST Segment Changes: {st_text}, "
        f"Pathological Q Waves: {_yes_no('pathologic_q_wave')}, "
        f"T Wave Inversion: {_yes_no('t_wave_inversion')}, "
        f"Heart Rate: {_safe_get(clinical_data, 'hr', 0)} beats/minute, "
        f"P-R Interval: {_safe_get(clinical_data, 'pr_interval', 0)} ms, "
        f"QRS Duration: {_safe_get(clinical_data, 'qrs_duration', 0)} ms, "
        f"Q-T Interval: {_safe_get(clinical_data, 'qt_interval', 0)} ms, "
        f"Rv5: {_safe_get(clinical_data, 'rv5', 0)} mV, "
        f"Sv1: {_safe_get(clinical_data, 'sv1', 0)} mV, "
        f"Rv5+Sv1: {_safe_get(clinical_data, 'rv5_sv1', 0)} mV"
    )

    text = "".join(parts)
    if text.endswith(","):
        text = text[:-1]
    return text


def download_and_preprocess_image(url: str) -> Optional[torch.Tensor]:
    """从URL下载图像并预处理为(1, 1, 400, 400)的tensor。"""
    if not url:
        return None
    try:
        resp = requests.get(url, timeout=30)
        resp.raise_for_status()
        img = Image.open(io.BytesIO(resp.content))
        if img.mode != "L":
            img = img.convert("L")
        tensor = _IMG_TRANSFORM(img)  # (1, 400, 400)
        return tensor.unsqueeze(0)    # (1, 1, 400, 400)
    except Exception as e:
        logger.warning("下载图像失败 url=%s: %s", url, e)
        return None
