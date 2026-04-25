<template>
  <div>
    <div class="page-header">
      <div>
        <h2>{{ isEditMode ? '编辑筛查资料' : '新建筛查' }}</h2>
        <p class="sub">
          {{ isEditMode
            ? `正在修改筛查 ${screeningInfo?.screening_no || ''}，可随时返回详情放弃修改`
            : '按步骤填写临床指标并上传眼底影像，完成后提交 AI 分析' }}
        </p>
      </div>
      <el-button
        v-if="isEditMode"
        size="default"
        @click="goBackToDetail"
      >
        <el-icon style="margin-right:4px"><ArrowLeft /></el-icon>返回筛查详情
      </el-button>
    </div>

    <!-- 步骤条 -->
    <el-card class="step-card">
      <el-steps :active="step" finish-status="success" align-center>
        <el-step title="选择患者" icon="User" />
        <el-step title="临床资料" icon="EditPen" />
        <el-step title="眼底图像" icon="Picture" />
        <el-step title="提交分析" icon="Promotion" />
      </el-steps>
    </el-card>

    <!-- Step 0：选择患者 -->
    <el-card v-show="step === 0" class="step-body">
      <div class="step-title"><el-icon><User /></el-icon> 请先选择或查找患者</div>
      <el-row :gutter="20" align="middle" style="margin-top:20px">
        <el-col :span="14">
          <el-select
            v-model="patientId"
            filterable
            placeholder="输入患者编号或姓名搜索…"
            size="large"
            style="width:100%"
          >
            <el-option
              v-for="p in patients"
              :key="p.id"
              :label="`${p.patient_no}  ${p.name || ''}`"
              :value="p.id"
            >
              <div class="patient-option">
                <el-tag size="small" type="info" effect="plain" style="font-family:monospace">{{ p.patient_no }}</el-tag>
                <span>{{ p.name || '（未填写姓名）' }}</span>
                <el-tag size="small" :type="p.gender === 1 ? 'primary' : 'danger'" effect="light">{{ p.gender === 1 ? '男' : '女' }}</el-tag>
              </div>
            </el-option>
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" size="large" :disabled="!patientId" :loading="creating" @click="createRecord" style="width:100%">
            <el-icon><ArrowRight /></el-icon>下一步
          </el-button>
        </el-col>
        <el-col :span="6">
          <el-button size="large" @click="$router.push('/patients/new')" style="width:100%">
            <el-icon><Plus /></el-icon>新建患者
          </el-button>
        </el-col>
      </el-row>
      <el-alert style="margin-top:16px" title="若患者尚未录入，请先点击「新建患者」，录入后返回此页选择。" type="info" :closable="false" show-icon />
    </el-card>

    <!-- Step 1：临床资料 -->
    <el-card v-show="step === 1" class="step-body">
      <div class="step-title"><el-icon><EditPen /></el-icon> 填写 45 项临床指标</div>
      <el-collapse v-model="activeNames" style="margin-top:16px">

        <!-- 基线 -->
        <el-collapse-item name="1">
          <template #title><span class="collapse-title">📋 基线信息</span></template>
          <el-alert style="margin-bottom:12px" title="性别和出生日期来自患者档案，不可在此修改；身高体重可按本次实测值更新。" type="info" :closable="false" show-icon />
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="性别" label-width="80px">
                <el-tag :type="clinical.patient.gender === 1 ? 'primary' : 'danger'" size="large" effect="light" style="font-size:14px;padding:0 16px;height:32px;line-height:30px">
                  {{ clinical.patient.gender === 1 ? '♂ 男' : '♀ 女' }}
                </el-tag>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="出生日期" label-width="80px">
                <el-input :model-value="clinical.patient.birth_date || '未填写'" readonly style="width:100%" />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="身高(cm)" label-width="80px">
                <el-input-number v-model="clinical.patient.height" :min="0" :step="0.1" :precision="1" controls-position="right" style="width:100%" />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="体重(kg)" label-width="80px">
                <el-input-number v-model="clinical.patient.weight" :min="0" :step="0.1" :precision="1" controls-position="right" style="width:100%" />
              </el-form-item>
            </el-col>
          </el-row>
        </el-collapse-item>

        <!-- 病史 / 用药 -->
        <el-collapse-item name="2">
          <template #title><span class="collapse-title">🏥 既往病史 / 用药</span></template>
          <el-row :gutter="32">
            <el-col :span="12">
              <div class="section-sub">既往病史</div>
              <div class="chk-grid">
                <el-checkbox
                  v-for="[k, label] in historyEntries"
                  :key="k"
                  v-model="clinical.medical_history[k]"
                  :true-label="1"
                  :false-label="0"
                  class="chk-item"
                >{{ label }}</el-checkbox>
              </div>
            </el-col>
            <el-col :span="12">
              <div class="section-sub">用药情况</div>
              <div class="chk-grid">
                <el-checkbox
                  v-for="[k, label] in medEntries"
                  :key="k"
                  v-model="clinical.medication[k]"
                  :true-label="1"
                  :false-label="0"
                  class="chk-item"
                >{{ label }}</el-checkbox>
              </div>
            </el-col>
          </el-row>
        </el-collapse-item>

        <!-- 实验室检查 -->
        <el-collapse-item name="3">
          <template #title><span class="collapse-title">🔬 实验室检查 / 血压</span></template>
          <el-row :gutter="16">
            <el-col :span="6" v-for="f in labFields" :key="f.key" style="margin-bottom:12px">
              <div class="field-label">{{ f.label }}</div>
              <el-input-number
                v-model="clinical.lab_test[f.key]"
                :step="f.step"
                :precision="f.precision"
                controls-position="right"
                style="width:100%"
              />
              <div class="field-unit">{{ f.unit }}</div>
            </el-col>
          </el-row>
        </el-collapse-item>

        <!-- 心电图 -->
        <el-collapse-item name="4">
          <template #title><span class="collapse-title">💓 心电图</span></template>
          <el-row :gutter="16">
            <el-col :span="6" v-for="f in ecgFields" :key="f.key" style="margin-bottom:12px">
              <div class="field-label">{{ f.label }}</div>
              <el-input-number
                v-model="clinical.ecg_record[f.key]"
                :step="f.step"
                :precision="f.precision"
                :min="f.min"
                :max="f.max"
                controls-position="right"
                style="width:100%"
              />
              <div class="field-unit">{{ f.unit }}</div>
            </el-col>
          </el-row>
        </el-collapse-item>

        <!-- 胸痛 -->
        <el-collapse-item name="5">
          <template #title><span class="collapse-title">💢 胸痛症状</span></template>
          <el-row :gutter="32">
            <el-col :span="8">
              <div class="section-sub">疼痛部位</div>
              <div class="chk-grid">
                <el-checkbox v-for="[k,l] in painLocEntries" :key="k" v-model="clinical.chest_pain[k]" :true-label="1" :false-label="0" class="chk-item">{{ l }}</el-checkbox>
              </div>
            </el-col>
            <el-col :span="8">
              <div class="section-sub">疼痛性质</div>
              <div class="chk-grid">
                <el-checkbox v-for="[k,l] in painNatureEntries" :key="k" v-model="clinical.chest_pain[k]" :true-label="1" :false-label="0" class="chk-item">{{ l }}</el-checkbox>
              </div>
            </el-col>
            <el-col :span="8">
              <div class="section-sub">量化指标</div>
              <div v-for="f in painScoreFields" :key="f.key" style="margin-bottom:12px">
                <div class="field-label">{{ f.label }}</div>
                <el-slider v-model="clinical.chest_pain[f.key]" :min="f.min" :max="f.max" :marks="f.marks" show-stops />
              </div>
            </el-col>
          </el-row>
        </el-collapse-item>
      </el-collapse>

      <div class="step-footer">
        <el-button v-if="isEditMode" size="large" @click="goBackToDetail">
          <el-icon><Close /></el-icon>取消并返回
        </el-button>
        <el-button size="large" :disabled="isEditMode" @click="step = 0">
          <el-icon><ArrowLeft /></el-icon>上一步
        </el-button>
        <el-button type="primary" size="large" :loading="saving" @click="saveClinical">
          保存临床资料<el-icon><ArrowRight /></el-icon>
        </el-button>
      </div>
    </el-card>

    <!-- Step 2：眼底图像 -->
    <el-card v-show="step === 2" class="step-body">
      <div class="step-title"><el-icon><Picture /></el-icon> 上传眼底 OCT / OCTA 影像</div>
      <el-alert style="margin:16px 0" title="图像为选填项，未上传时算法将仅基于临床指标给出初筛参考。" type="info" :closable="false" show-icon />
      <el-row :gutter="16">
        <el-col v-for="slot in uploadSlots" :key="slot.key" :span="8" style="margin-bottom:16px">
          <div class="upload-slot" :class="{ 'uploaded': slotUploaded[slot.key] }">
            <div class="upload-slot-label">
              <el-tag :type="slot.eye === 1 ? 'primary' : 'success'" size="small" effect="light">
                {{ slot.eye === 1 ? '左眼' : '右眼' }}
              </el-tag>
              <span>{{ slot.label2 }}</span>
              <el-tag v-if="slotUploaded[slot.key]" size="small" type="success" effect="plain" style="margin-left:auto">
                <el-icon><CircleCheckFilled /></el-icon>已上传
              </el-tag>
            </div>

            <!-- 已上传：预览图 + 替换/删除按钮 -->
            <template v-if="slotImages[slot.key]">
              <el-image
                :src="slotImages[slot.key]"
                fit="cover"
                class="upload-preview"
                :preview-src-list="[slotImages[slot.key]]"
              />
              <div class="upload-actions">
                <el-button
                  size="small"
                  plain
                  @click="triggerReplace(slot.key)"
                >
                  <el-icon><Refresh /></el-icon>替换
                </el-button>
                <el-button
                  size="small"
                  type="danger"
                  plain
                  :loading="deletingSlot === slot.key"
                  @click="onDelete(slot)"
                >
                  <el-icon><Delete /></el-icon>删除
                </el-button>
                <input
                  :ref="(el) => (replaceInputs[slot.key] = el)"
                  type="file"
                  accept="image/*,.dcm,.tiff"
                  @change="(e) => onFile(e, slot)"
                  style="display:none"
                />
              </div>
            </template>

            <!-- 未上传：选择文件按钮 -->
            <label v-else class="upload-btn">
              <el-icon><Upload /></el-icon>
              选择文件
              <input type="file" accept="image/*,.dcm,.tiff" @change="(e) => onFile(e, slot)" style="display:none" />
            </label>
          </div>
        </el-col>
      </el-row>
      <div class="step-footer">
        <el-button v-if="isEditMode" size="large" @click="goBackToDetail">
          <el-icon><Close /></el-icon>完成修改，返回详情
        </el-button>
        <el-button size="large" @click="step = 1"><el-icon><ArrowLeft /></el-icon>上一步</el-button>
        <el-button type="primary" size="large" @click="step = 3">下一步<el-icon><ArrowRight /></el-icon></el-button>
      </div>
    </el-card>

    <!-- Step 3：确认提交 -->
    <el-card v-show="step === 3" class="step-body">
      <div class="step-title"><el-icon><Promotion /></el-icon> 确认并提交分析</div>
      <el-descriptions :column="2" border style="margin-top:20px">
        <el-descriptions-item label="筛查编号">
          <span class="mono">{{ screeningInfo?.screening_no || '—' }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="筛查 ID">{{ screeningId }}</el-descriptions-item>
        <el-descriptions-item label="患者">{{ selectedPatientLabel }}</el-descriptions-item>
        <el-descriptions-item label="图像">已上传 {{ uploadedCount }} 张</el-descriptions-item>
      </el-descriptions>
      <el-alert
        style="margin-top:16px"
        title="提交后将调用 AI 算法对临床指标与眼底影像进行多模态分析，预计耗时数秒至数分钟。"
        type="warning"
        :closable="false"
        show-icon
      />
      <div class="step-footer">
        <el-button v-if="isEditMode" size="large" @click="goBackToDetail">
          <el-icon><Close /></el-icon>返回详情
        </el-button>
        <el-button size="large" @click="step = 2"><el-icon><ArrowLeft /></el-icon>上一步</el-button>
        <el-button type="success" size="large" :loading="submitting" @click="doSubmit">
          <el-icon><Promotion /></el-icon>立即提交分析
        </el-button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { fetchPatients } from '@/api/patient'
import { createScreening, saveClinical as putClinical, submitScreening, uploadScreeningImage, fetchScreening, deleteScreeningImage } from '@/api/screening'

const route = useRoute()
const router = useRouter()

const step = ref(0)
const patientId = ref(null)
const screeningId = ref(null)
const screeningInfo = ref(null)
const patients = ref([])
const saving = ref(false)
const creating = ref(false)
const submitting = ref(false)
const slotUploaded = reactive({})
const slotImages = reactive({})  // 槽位 -> 图片 URL（用于回显缩略图）
const slotImageIds = reactive({})  // 槽位 -> 图片 DB id（用于删除）
const deletingSlot = ref(null)
const replaceInputs = {}

// 编辑模式：从详情页带 screening_id 跳过来
const isEditMode = computed(() => !!route.query.screening_id)

// 临床资料是否被用户修改过（用于返回前的 confirm 提示）
const clinicalDirty = ref(false)

function triggerReplace(slotKey) {
  replaceInputs[slotKey]?.click()
}

// 返回筛查详情；若有未保存的修改，先让用户确认
async function goBackToDetail() {
  const sid = route.query.screening_id
  if (!sid) return
  if (clinicalDirty.value) {
    try {
      await ElMessageBox.confirm(
        '你修改的临床资料尚未保存，确定放弃并返回详情页吗？',
        '放弃修改',
        {
          type: 'warning',
          confirmButtonText: '放弃修改',
          cancelButtonText: '继续编辑',
        },
      )
    } catch {
      return
    }
  }
  router.push(`/screenings/${sid}`)
}
const activeNames = ref(['1', '2', '3', '4', '5'])

// ── 中文映射 ──
const historyEntries = [
  ['hypertension', '高血压'],
  ['diabetes_mellitus', '糖尿病'],
  ['smoking', '吸烟史'],
  ['cerebral_infarction', '脑梗塞'],
  ['heart_failure', '心力衰竭'],
]
const medEntries = [
  ['beta_blockers', 'β受体阻滞剂'],
  ['acei_or_arb', 'ACEI/ARB'],
  ['mra', 'MRA'],
  ['diuretics', '利尿剂'],
  ['ccb', 'CCB'],
  ['antiplatelet', '抗血小板'],
  ['anticoagulant', '抗凝药'],
  ['statin', '他汀类'],
  ['insulin', '胰岛素'],
  ['oral_hypoglycemic', '口服降糖药'],
  ['glp1', 'GLP-1'],
]
const painLocEntries = [
  ['left_precordial', '左胸前区'],
  ['right_chest', '右胸'],
  ['left_shoulder', '左肩'],
  ['left_upper_arm', '左上臂'],
  ['neck', '颈部'],
  ['back', '背部'],
  ['abdominal', '腹部'],
  ['other_location', '其他部位'],
]
const painNatureEntries = [
  ['crushing_pain', '压榨性'],
  ['dull_pain', '闷痛'],
  ['sore_pain', '酸痛'],
  ['burning_pain', '灼痛'],
  ['stabbing_pain', '刺痛'],
  ['pricking_pain', '针刺痛'],
]
const painScoreFields = [
  { key: 'duration', label: '持续时间', min: 0, max: 4, marks: { 0: '无', 1: '<1m', 2: '1-15m', 3: '15-30m', 4: '>30m' } },
  { key: 'aggravating_factor', label: '诱发因素', min: 0, max: 3, marks: { 0: '无', 1: '无明显', 2: '活动中', 3: '活动后' } },
  { key: 'relieving_factor', label: '缓解因素', min: 0, max: 4, marks: { 0: '无', 1: '无缓解', 2: '<1m', 3: '1-15m', 4: '>15m' } },
]

const labFields = [
  { key: 'wbc', label: 'WBC 白细胞', unit: '×10⁹/L', step: 0.01, precision: 2 },
  { key: 'alb', label: 'ALB 白蛋白', unit: 'g/L', step: 0.01, precision: 2 },
  { key: 'tc', label: 'TC 总胆固醇', unit: 'mmol/L', step: 0.01, precision: 2 },
  { key: 'tg', label: 'TG 甘油三酯', unit: 'mmol/L', step: 0.01, precision: 2 },
  { key: 'ldl_c', label: 'LDL-C', unit: 'mmol/L', step: 0.01, precision: 2 },
  { key: 'hdl_c', label: 'HDL-C', unit: 'mmol/L', step: 0.01, precision: 2 },
  { key: 'creatinine', label: '肌酐', unit: 'μmol/L', step: 0.1, precision: 1 },
  { key: 'fbg', label: 'FBG 空腹血糖', unit: 'mmol/L', step: 0.01, precision: 2 },
  { key: 'sbp', label: '收缩压', unit: 'mmHg', step: 1, precision: 0 },
  { key: 'dbp', label: '舒张压', unit: 'mmHg', step: 1, precision: 0 },
]

const ecgFields = [
  { key: 'hr', label: '心率 HR', unit: '次/分', step: 1, precision: 0 },
  { key: 'pr_interval', label: 'P-R 间期', unit: 'ms', step: 1, precision: 0 },
  { key: 'qrs_duration', label: 'QRS 时限', unit: 'ms', step: 1, precision: 0 },
  { key: 'qt_interval', label: 'QT 间期', unit: 'ms', step: 1, precision: 0 },
  { key: 'rv5', label: 'RV5', unit: 'mV', step: 0.01, precision: 2 },
  { key: 'sv1', label: 'SV1', unit: 'mV', step: 0.01, precision: 2 },
  { key: 'rv5_sv1', label: 'RV5+SV1', unit: 'mV', step: 0.01, precision: 2 },
  { key: 'st_segment_change', label: 'ST段改变', unit: '0无 1压低 2抬高', step: 1, precision: 0, min: 0, max: 2 },
  { key: 'pathologic_q_wave', label: '病理性Q波', unit: '0否 1是', step: 1, precision: 0, min: 0, max: 1 },
  { key: 't_wave_inversion', label: 'T波倒置', unit: '0否 1是', step: 1, precision: 0, min: 0, max: 1 },
]

const uploadSlots = [
  { key: 'lo', label: '左眼 OCT', label2: 'OCT', eye: 1, type: 1 },
  { key: 'la', label: '左眼 OCTA', label2: 'OCTA', eye: 1, type: 2 },
  { key: 'lp', label: '左眼 投影图', label2: '投影图', eye: 1, type: 3 },
  { key: 'ro', label: '右眼 OCT', label2: 'OCT', eye: 2, type: 1 },
  { key: 'ra', label: '右眼 OCTA', label2: 'OCTA', eye: 2, type: 2 },
  { key: 'rp', label: '右眼 投影图', label2: '投影图', eye: 2, type: 3 },
]

function emptyClinical() {
  const mh = {}; historyEntries.forEach(([k]) => { mh[k] = 0 })
  const md = {}; medEntries.forEach(([k]) => { md[k] = 0 })
  const cp = {}
  ;[...painLocEntries, ...painNatureEntries].forEach(([k]) => { cp[k] = 0 })
  cp.duration = 0; cp.aggravating_factor = 0; cp.relieving_factor = 0
  return {
    patient: { gender: 1, birth_date: '', height: null, weight: null },
    medical_history: mh,
    medication: md,
    lab_test: { wbc: null, alb: null, tc: null, tg: null, ldl_c: null, hdl_c: null, creatinine: null, fbg: null, sbp: null, dbp: null },
    ecg_record: { hr: null, pr_interval: null, qrs_duration: null, qt_interval: null, rv5: null, sv1: null, rv5_sv1: null, st_segment_change: 0, pathologic_q_wave: 0, t_wave_inversion: 0 },
    chest_pain: cp,
  }
}

const clinical = reactive(emptyClinical())

const selectedPatientLabel = computed(() => {
  const p = patients.value.find(x => x.id === patientId.value)
  return p ? `${p.patient_no}  ${p.name || ''}` : '—'
})

const uploadedCount = computed(() => Object.values(slotUploaded).filter(Boolean).length)

async function loadPatients() {
  try {
    const data = await fetchPatients({ page: 1, page_size: 500 })
    patients.value = data.list || []
    const q = route.query.patient_id
    if (q) patientId.value = Number(q)
  } catch { /* */ }
}

// 从详情页继续编辑：加载已存在的筛查 + 跳到指定步骤
async function loadExistingScreening() {
  const sid = route.query.screening_id
  if (!sid) return
  try {
    const d = await fetchScreening(sid)
    screeningId.value = Number(sid)
    screeningInfo.value = { id: Number(sid), screening_no: d.screening_no }
    patientId.value = d.patient_id

    // 回填已有资料到表单
    const p = d.patient
    if (p) {
      clinical.patient.gender = p.gender ?? 1
      clinical.patient.birth_date = p.birth_date ? p.birth_date.slice(0, 10) : ''
      clinical.patient.height = p.height ?? null
      clinical.patient.weight = p.weight ?? null
      clinical.patient.name = p.name || ''
      if (p.medical_history) Object.assign(clinical.medical_history, p.medical_history)
      if (p.medication) Object.assign(clinical.medication, p.medication)
    }
    if (d.lab_test) Object.assign(clinical.lab_test, d.lab_test)
    if (d.ecg_record) Object.assign(clinical.ecg_record, d.ecg_record)
    if (d.chest_pain) Object.assign(clinical.chest_pain, d.chest_pain)

    // 回填已上传的图像标记 + 缩略图 + DB id
    // key 规则： eye(l/r) + type(o/a/p)
    const typeKeyMap = { 1: 'o', 2: 'a', 3: 'p' }
    for (const im of (d.images || [])) {
      const eyeKey = im.eye_side === 1 ? 'l' : 'r'
      const typeKey = typeKeyMap[im.image_type]
      if (typeKey) {
        const slotKey = `${eyeKey}${typeKey}`
        slotUploaded[slotKey] = true
        slotImages[slotKey] = im.file_path
        slotImageIds[slotKey] = im.id
      }
    }

    // 跳到指定步骤
    const targetStep = Number(route.query.step ?? 1)
    step.value = Math.max(1, Math.min(3, targetStep))
    ElMessage.info('已加载未完成的筛查记录')

    // 回填完成后，下一轮起开始监听 clinical 变化，标记"有未保存修改"
    // 使用 nextTick 确保本次回填不会触发 dirty
    await nextTick()
    clinicalDirty.value = false
    watch(
      () => clinical,
      () => { clinicalDirty.value = true },
      { deep: true },
    )
  } catch {
    ElMessage.error('加载筛查记录失败')
  }
}

async function createRecord() {
  creating.value = true
  try {
    const rec = await createScreening({ patient_id: patientId.value })
    screeningId.value = rec.id
    screeningInfo.value = rec
    // 用已选患者数据预填基线信息
    const p = patients.value.find(x => x.id === patientId.value)
    if (p) {
      clinical.patient.gender = p.gender ?? 1
      clinical.patient.birth_date = p.birth_date ? p.birth_date.slice(0, 10) : ''
      clinical.patient.height = p.height ?? null
      clinical.patient.weight = p.weight ?? null
    }
    step.value = 1
    ElMessage.success('筛查记录已创建')
  } catch { /* */ }
  finally { creating.value = false }
}

function buildClinicalPayload() {
  const p = { ...clinical.patient }
  if (p.birth_date) p.birth_date = `${p.birth_date}T00:00:00Z`
  return { patient: p, medical_history: { ...clinical.medical_history }, medication: { ...clinical.medication }, lab_test: { ...clinical.lab_test }, ecg_record: { ...clinical.ecg_record }, chest_pain: { ...clinical.chest_pain } }
}

async function saveClinical() {
  if (!screeningId.value) return
  saving.value = true
  try {
    await putClinical(screeningId.value, buildClinicalPayload())
    clinicalDirty.value = false
    ElMessage.success('临床资料已保存')
    // 编辑模式下保存完直接回详情，避免用户困在流程里
    if (isEditMode.value) {
      router.push(`/screenings/${screeningId.value}`)
      return
    }
    step.value = 2
  } catch { /* */ }
  finally { saving.value = false }
}

async function onFile(ev, slot) {
  const file = ev.target.files?.[0]
  if (!file || !screeningId.value) return
  const fd = new FormData()
  fd.append('file', file)
  fd.append('eye_side', String(slot.eye))
  fd.append('image_type', String(slot.type))
  try {
    const res = await uploadScreeningImage(screeningId.value, fd)
    slotUploaded[slot.key] = true
    slotImages[slot.key] = res?.file_path || res?.path || URL.createObjectURL(file)
    if (res?.id) slotImageIds[slot.key] = res.id
    ElMessage.success(`${slot.label} 上传成功`)
  } catch { /* */ }
  ev.target.value = ''
}

async function onDelete(slot) {
  const imgId = slotImageIds[slot.key]
  if (!imgId || !screeningId.value) {
    // 没有 db id，可能只是临时 URL，本地清掉就行
    delete slotImages[slot.key]
    delete slotUploaded[slot.key]
    delete slotImageIds[slot.key]
    return
  }
  try {
    await ElMessageBox.confirm(`确定删除 ${slot.label} 吗？`, '删除确认', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }
  deletingSlot.value = slot.key
  try {
    await deleteScreeningImage(screeningId.value, imgId)
    delete slotImages[slot.key]
    delete slotUploaded[slot.key]
    delete slotImageIds[slot.key]
    ElMessage.success(`${slot.label} 已删除`)
  } catch { /* */ }
  finally { deletingSlot.value = null }
}

async function doSubmit() {
  submitting.value = true
  try {
    await submitScreening(screeningId.value)
    ElMessage.success('已提交 AI 分析，请稍候查看结果')
    router.push(`/screenings/${screeningId.value}`)
  } catch { /* */ }
  finally { submitting.value = false }
}

onMounted(async () => {
  await loadPatients()
  await loadExistingScreening()
})
</script>

<style scoped>
.sub { font-size: 13px; color: #6b7280; margin: 4px 0 0; }

.step-card { margin-bottom: 16px; }
.step-card :deep(.el-card__body) { padding: 20px 40px; }

.step-body :deep(.el-card__body) { padding: 24px 28px; }

.step-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 700;
  color: #111827;
}

.step-footer {
  display: flex;
  gap: 12px;
  margin-top: 24px;
  padding-top: 20px;
  border-top: 1px solid #e8edf3;
}

.patient-option { display: flex; align-items: center; gap: 8px; }

.collapse-title { font-weight: 600; font-size: 14px; color: #374151; }

.section-sub {
  font-size: 12px;
  font-weight: 700;
  color: #6b7280;
  text-transform: uppercase;
  letter-spacing: .06em;
  margin-bottom: 10px;
  padding-bottom: 6px;
  border-bottom: 1px solid #f3f4f6;
}

.chk-grid { display: flex; flex-direction: column; gap: 8px; }
.chk-item { margin-right: 0 !important; }

.field-label { font-size: 12px; color: #6b7280; margin-bottom: 4px; font-weight: 500; }
.field-unit { font-size: 11px; color: #9ca3af; margin-top: 3px; }

/* 上传槽 */
.upload-slot {
  border: 2px dashed #d1d5db;
  border-radius: 10px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  transition: border-color .2s;
  background: #fafafa;
}

.upload-slot.uploaded { border-color: #16a34a; background: #f0fdf4; }

.upload-slot-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  font-weight: 600;
  color: #374151;
  width: 100%;
}

.upload-preview {
  width: 100%;
  height: 140px;
  border-radius: 8px;
  background: #0f172a;
  object-fit: cover;
}
.upload-preview :deep(img) {
  border-radius: 8px;
}

.upload-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 18px;
  background: #fff;
  border: 1px solid #d1d5db;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
  color: #374151;
  transition: all .15s;
}
.upload-btn:hover { border-color: #2563eb; color: #2563eb; background: #eff6ff; }

.upload-actions {
  display: flex;
  gap: 8px;
  width: 100%;
  justify-content: center;
}
.upload-actions .el-button + .el-button {
  margin-left: 0;
}
</style>
