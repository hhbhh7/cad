<template>
  <div v-loading="loading">
    <!-- 顶部返回 -->
    <div class="detail-header">
      <el-button link @click="$router.back()">
        <el-icon><ArrowLeft /></el-icon>返回列表
      </el-button>
      <h2 style="margin:0">筛查详情</h2>
      <span class="mono text-muted">{{ data?.screening_no }}</span>
    </div>

    <!-- 状态进度 -->
    <el-card class="progress-card" v-if="data">
      <el-steps :active="stepIndex" finish-status="success" align-center>
        <el-step title="资料收集" />
        <el-step title="算法分析" :status="data.status === 2 ? 'process' : undefined" />
        <el-step title="结果审核" />
        <el-step title="完成" />
      </el-steps>
    </el-card>

    <!-- 算法分析中提示 -->
    <el-alert
      v-if="data?.status === 2"
      title="算法模型正在分析中，请稍候…"
      type="warning"
      show-icon
      :closable="false"
      style="margin:16px 0"
    />

    <!-- 未完成筛查的继续操作入口 -->
    <el-card v-if="data && data.status < 2" class="continue-card" style="margin-top:16px">
      <div class="continue-inner">
        <div class="continue-icon" :class="data.status === 0 ? 'icon-pending' : 'icon-ready'">
          <el-icon v-if="data.status === 0"><EditPen /></el-icon>
          <el-icon v-else><Picture /></el-icon>
        </div>
        <div class="continue-text">
          <div class="continue-title">{{ continueTitle }}</div>
          <div class="continue-desc">{{ continueDesc }}</div>
        </div>
        <div class="continue-actions">
          <el-button size="large" @click="editClinical">
            <el-icon style="margin-right:4px"><EditPen /></el-icon>修改临床资料
          </el-button>
          <el-button type="primary" size="large" @click="continueEditing">
            {{ continueButtonText }}<el-icon style="margin-left:4px"><ArrowRight /></el-icon>
          </el-button>
          <el-button
            v-if="data.status === 1"
            type="success"
            size="large"
            :loading="submittingDirect"
            @click="submitDirectly"
          >
            <el-icon style="margin-right:4px"><Promotion /></el-icon>直接提交分析
          </el-button>
        </div>
      </div>
    </el-card>

    <!-- 已填资料预览（status >= 1 时显示） -->
    <el-card v-if="data && data.status >= 1 && data.status < 3" class="summary-card" style="margin-top:16px">
      <template #header>
        <div class="card-header-inner">
          <el-icon style="color:var(--brand)"><DocumentCopy /></el-icon>
          <span>已填资料概览</span>
        </div>
      </template>
      <el-descriptions :column="3" size="small">
        <el-descriptions-item label="患者编号">{{ data.patient?.patient_no || '—' }}</el-descriptions-item>
        <el-descriptions-item label="姓名">{{ data.patient?.name || '—' }}</el-descriptions-item>
        <el-descriptions-item label="性别">{{ data.patient?.gender === 1 ? '男' : '女' }}</el-descriptions-item>
        <el-descriptions-item label="血压">
          {{ data.lab_test ? `${data.lab_test.sbp ?? '?'} / ${data.lab_test.dbp ?? '?'} mmHg` : '未填' }}
        </el-descriptions-item>
        <el-descriptions-item label="心率">
          {{ data.ecg_record?.hr ? `${data.ecg_record.hr} bpm` : '未填' }}
        </el-descriptions-item>
        <el-descriptions-item label="已上传图像">
          {{ data.images?.length || 0 }} 张
        </el-descriptions-item>
      </el-descriptions>
    </el-card>

    <!-- 结果卡片 -->
    <el-row :gutter="16" class="result-row" v-if="data?.status >= 3">
      <!-- CAD 概率仪表 -->
      <el-col :span="8">
        <div class="result-card" :class="riskClass">
          <div class="result-label">CAD 风险评估</div>
          <div class="prob-ring">
            <el-progress
              type="circle"
              :percentage="Math.round((data.cad_probability ?? 0) * 100)"
              :color="riskColor"
              :stroke-width="10"
              :width="120"
            >
              <template #default>
                <div class="ring-inner">
                  <div class="ring-num">{{ ((data.cad_probability ?? 0) * 100).toFixed(1) }}<small>%</small></div>
                </div>
              </template>
            </el-progress>
          </div>
          <div class="risk-badge" :style="{ background: riskColor + '22', color: riskColor }">
            {{ riskText }}
          </div>
        </div>
      </el-col>

      <!-- 结论 -->
      <el-col :span="8">
        <div class="result-card result-conclusion">
          <div class="result-label">筛查结论</div>
          <div class="conclusion-icon" :class="data.cad_result === 1 ? 'icon-danger' : 'icon-ok'">
            <el-icon v-if="data.cad_result === 1" style="font-size:40px"><Warning /></el-icon>
            <el-icon v-else style="font-size:40px"><CircleCheckFilled /></el-icon>
          </div>
          <div class="conclusion-text" :class="data.cad_result === 1 ? 'text-danger' : 'text-ok'">
            {{ data.cad_result === 1 ? '疑似冠心病' : '未见明显异常' }}
          </div>
          <div class="conclusion-note">
            {{ data.cad_result === 1 ? '建议进一步冠脉造影检查' : '请结合临床综合判断' }}
          </div>
        </div>
      </el-col>

      <!-- 算法信息 -->
      <el-col :span="8">
        <div class="result-card result-meta">
          <div class="result-label">分析信息</div>
          <div class="meta-list">
            <div class="meta-item">
              <span class="meta-key">模型版本</span>
              <span class="meta-val">{{ data.algorithm_version || '—' }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-key">分析耗时</span>
              <span class="meta-val">{{ data.algorithm_cost_ms != null ? data.algorithm_cost_ms + ' ms' : '—' }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-key">分析时间</span>
              <span class="meta-val">{{ (data.algorithm_called_at || '').slice(0, 19).replace('T', ' ') || '—' }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-key">风险等级</span>
              <el-tag size="small" :type="riskTagType">{{ riskText }}</el-tag>
            </div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 学术验证：数据集金标准对比（仅对 CHD 数据集导入的样本可见） -->
    <el-card
      v-if="data?.status >= 3 && data.ground_truth !== null && data.ground_truth !== undefined"
      class="validation-card"
      :class="predictionCorrect ? 'validation-correct' : 'validation-wrong'"
      style="margin-top:16px"
    >
      <template #header>
        <div class="card-header-inner">
          <el-icon :style="{ color: predictionCorrect ? '#22c55e' : '#f97316' }">
            <component :is="predictionCorrect ? 'CircleCheckFilled' : 'WarningFilled'" />
          </el-icon>
          <span>学术验证对比</span>
          <el-tag size="small" type="info" effect="plain" style="margin-left:auto">
            来自 CHD 公开数据集
          </el-tag>
        </div>
      </template>

      <el-row :gutter="16" align="middle">
        <el-col :span="8">
          <div class="validation-item">
            <div class="validation-label">模型预测</div>
            <div class="validation-value" :class="data.cad_result === 1 ? 'text-danger' : 'text-ok'">
              {{ data.cad_result === 1 ? '冠心病 (CAD)' : '无冠心病' }}
            </div>
            <div class="validation-sub">概率 {{ ((data.cad_probability ?? 0) * 100).toFixed(1) }}%</div>
          </div>
        </el-col>

        <el-col :span="8">
          <div class="validation-arrow">
            <el-icon :color="predictionCorrect ? '#22c55e' : '#f97316'" :size="36">
              <component :is="predictionCorrect ? 'CircleCheck' : 'Close'" />
            </el-icon>
            <div class="validation-verdict" :class="predictionCorrect ? 'text-ok' : 'text-warn'">
              {{ predictionCorrect ? '预测正确' : '预测错误' }}
            </div>
          </div>
        </el-col>

        <el-col :span="8">
          <div class="validation-item">
            <div class="validation-label">真实诊断（金标准）</div>
            <div class="validation-value" :class="data.ground_truth === 1 ? 'text-danger' : 'text-ok'">
              {{ data.ground_truth === 1 ? '冠心病 (CAD)' : '无冠心病' }}
            </div>
            <div class="validation-sub">{{ data.ground_source === 'chd_dataset' ? 'CHD 数据集金标准' : '手工标注' }}</div>
          </div>
        </el-col>
      </el-row>
      <el-alert
        :title="predictionCorrect
          ? '本次预测与数据集金标准一致，模型在该样本上判别正确。'
          : '本次预测与金标准不一致，属于模型误判样本，仅供学术分析参考。'"
        :type="predictionCorrect ? 'success' : 'warning'"
        :closable="false"
        show-icon
        style="margin-top:12px"
      />
    </el-card>

    <!-- 眼底图像 -->
    <el-card style="margin-top:16px" v-if="data?.images?.length">
      <template #header>
        <div class="card-header-inner">
          <el-icon style="color:#7c3aed"><Picture /></el-icon>
          <span>眼底影像</span>
          <el-tag size="small" type="info" effect="plain" style="margin-left:auto">{{ data.images.length }} 张</el-tag>
        </div>
      </template>
      <el-row :gutter="12">
        <el-col :span="8" v-for="im in data.images" :key="im.id" style="margin-bottom:12px">
          <div class="img-card">
            <div class="img-meta">
              <el-tag size="small" :type="im.eye_side === 1 ? 'primary' : 'success'" effect="light">
                {{ im.eye_side === 1 ? '左眼' : '右眼' }}
              </el-tag>
              <el-tag size="small" type="info" effect="plain">{{ imageTypeText(im.image_type) }}</el-tag>
            </div>
            <el-image
              :src="im.file_path"
              fit="contain"
              style="width:100%;height:180px;border-radius:8px;background:#f8fafc"
              :preview-src-list="[im.file_path]"
            />
          </div>
        </el-col>
      </el-row>
    </el-card>

    <!-- 审核区域 -->
    <el-card style="margin-top:16px" v-if="data?.status === 3">
      <template #header>
        <div class="card-header-inner">
          <el-icon style="color:#d97706"><EditPen /></el-icon>
          <span>医生审核</span>
        </div>
      </template>
      <el-input
        v-model="reviewComment"
        type="textarea"
        :rows="3"
        placeholder="请输入审核意见（可选）"
        style="margin-bottom:12px"
      />
      <div style="display:flex;gap:10px">
        <el-button type="success" @click="review(true)">
          <el-icon><CircleCheck /></el-icon>审核通过
        </el-button>
        <el-button type="warning" @click="review(false)">
          <el-icon><RefreshLeft /></el-icon>驳回重审
        </el-button>
      </div>
    </el-card>

    <!-- 已审核标记 -->
    <el-alert
      v-if="data?.status >= 4"
      :title="`已于 ${(data.reviewed_at || '').slice(0,10)} 完成审核`"
      :description="data.review_comment || ''"
      type="success"
      show-icon
      :closable="false"
      style="margin-top:16px"
    />
  </div>
</template>

<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { fetchScreening, reviewScreening, submitScreening } from '@/api/screening'

const route = useRoute()
const router = useRouter()
const id = route.params.id
const data = ref(null)
const loading = ref(false)
const reviewComment = ref('')
const submittingDirect = ref(false)
let timer

const statusMap = { 0: '待完善资料', 1: '资料已完善', 2: '算法处理中', 3: '已出结果', 4: '已审核', 5: '已生成报告' }

const stepIndex = computed(() => {
  const s = data.value?.status ?? 0
  if (s <= 1) return 0
  if (s === 2) return 1
  if (s === 3) return 2
  return 3
})

// ── 未完成筛查的文案 ──
const continueTitle = computed(() => {
  const s = data.value?.status ?? 0
  if (s === 0) return '临床资料尚未完善'
  if (s === 1) return '资料已完善，待上传影像或提交分析'
  return ''
})

const continueDesc = computed(() => {
  const s = data.value?.status ?? 0
  if (s === 0) return '请继续填写患者基线信息、既往病史、用药记录、化验与心电图数据'
  if (s === 1) return '可以继续上传眼底 OCT/OCTA/投影图像，或直接提交 AI 分析'
  return ''
})

const continueButtonText = computed(() => {
  const s = data.value?.status ?? 0
  if (s === 0) return '继续填写资料'
  if (s === 1) return '上传眼底图像'
  return '继续'
})

function continueEditing() {
  const s = data.value?.status ?? 0
  // step: 0=选患者 1=临床资料 2=图像 3=提交
  const targetStep = s === 0 ? 1 : 2
  router.push({
    path: '/screenings/new',
    query: { screening_id: id, step: targetStep },
  })
}

// 永远跳到临床资料步骤，用于"修改"
function editClinical() {
  router.push({
    path: '/screenings/new',
    query: { screening_id: id, step: 1 },
  })
}

async function submitDirectly() {
  submittingDirect.value = true
  try {
    await submitScreening(id)
    ElMessage.success('已提交 AI 分析，请稍候查看结果')
    load()
  } catch { /* */ }
  finally { submittingDirect.value = false }
}


const riskColor = computed(() => {
  const p = data.value?.cad_probability ?? 0
  if (p >= 0.65) return '#dc2626'
  if (p >= 0.35) return '#d97706'
  return '#16a34a'
})

const riskText = computed(() => {
  const p = data.value?.cad_probability ?? 0
  if (p >= 0.65) return '高风险'
  if (p >= 0.35) return '中风险'
  return '低风险'
})

const riskClass = computed(() => {
  const p = data.value?.cad_probability ?? 0
  if (p >= 0.65) return 'risk-high'
  if (p >= 0.35) return 'risk-mid'
  return 'risk-low'
})

const riskTagType = computed(() => {
  const p = data.value?.cad_probability ?? 0
  if (p >= 0.65) return 'danger'
  if (p >= 0.35) return 'warning'
  return 'success'
})

// 学术验证：模型预测与数据集金标准是否一致
const predictionCorrect = computed(() => {
  const d = data.value
  if (!d) return false
  if (d.ground_truth === null || d.ground_truth === undefined) return false
  if (d.cad_result === null || d.cad_result === undefined) return false
  return Number(d.cad_result) === Number(d.ground_truth)
})

function imageTypeText(t) {
  return { 1: 'OCT', 2: 'OCTA', 3: '投影图' }[t] ?? `类型${t}`
}

async function load() {
  loading.value = true
  try {
    const d = await fetchScreening(id)
    data.value = d
    if (d.status === 2) {
      if (!timer) timer = setInterval(load, 3000)
    } else if (timer) {
      clearInterval(timer); timer = null
    }
  } catch { /* */ }
  finally { loading.value = false }
}

async function review(pass) {
  try {
    await reviewScreening(id, { pass, comment: reviewComment.value })
    ElMessage.success(pass ? '审核通过' : '已驳回')
    load()
  } catch { /* */ }
}

onMounted(load)
onUnmounted(() => { if (timer) clearInterval(timer) })
</script>

<style scoped>
.detail-header {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 20px;
}
.mono { font-family: monospace; font-size: 13px; }
.text-muted { color: #9ca3af; }

.progress-card { margin-bottom: 0; }
.progress-card :deep(.el-card__body) { padding: 20px 32px; }

/* 结果区 */
.result-row { margin-top: 16px; }

.result-card {
  background: #fff;
  border: 1px solid #e8edf3;
  border-radius: 14px;
  padding: 24px;
  height: 220px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
}

.result-label {
  font-size: 13px;
  color: #6b7280;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: .04em;
  align-self: flex-start;
  width: 100%;
}

.risk-high { border-top: 3px solid #dc2626; }
.risk-mid  { border-top: 3px solid #d97706; }
.risk-low  { border-top: 3px solid #16a34a; }

.ring-inner { text-align: center; }
.ring-num { font-size: 22px; font-weight: 700; color: #111827; }
.ring-num small { font-size: 13px; font-weight: 400; }

.risk-badge {
  font-size: 13px;
  font-weight: 700;
  padding: 4px 16px;
  border-radius: 20px;
  letter-spacing: .04em;
}

.conclusion-icon { line-height: 1; }
.icon-danger { color: #dc2626; }
.icon-ok { color: #16a34a; }

.conclusion-text { font-size: 20px; font-weight: 700; }
.text-danger { color: #dc2626; }
.text-ok { color: #16a34a; }
.conclusion-note { font-size: 12px; color: #9ca3af; }

.result-meta { align-items: flex-start; justify-content: flex-start; gap: 0; }
.meta-list { width: 100%; display: flex; flex-direction: column; gap: 10px; }
.meta-item { display: flex; justify-content: space-between; align-items: center; font-size: 13px; }
.meta-key { color: #9ca3af; }
.meta-val { color: #374151; font-weight: 500; }

/* 图像 */
.card-header-inner { display: flex; align-items: center; gap: 8px; font-weight: 600; }

.img-card { border: 1px solid #e8edf3; border-radius: 10px; padding: 10px; background: #fff; }
.img-meta { display: flex; gap: 6px; margin-bottom: 8px; }

/* ── 未完成筛查的继续操作卡片 ── */
.continue-card :deep(.el-card__body) {
  padding: 24px 28px !important;
}
.continue-inner {
  display: flex;
  align-items: center;
  gap: 20px;
}
.continue-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  font-size: 26px;
}
.icon-pending {
  background: #fef3c7;
  color: #d97706;
}
.icon-ready {
  background: var(--brand-soft);
  color: var(--brand);
}
.continue-text { flex: 1; }
.continue-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 4px;
}
.continue-desc {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.5;
}
.continue-actions {
  display: flex;
  gap: 10px;
}

/* 资料概览 */
.summary-card :deep(.el-card__body) { padding: 20px 24px !important; }

/* 学术验证对比卡片 */
.validation-card {
  border: 1px solid transparent;
  transition: border-color 0.3s;
}
.validation-card.validation-correct { border-color: #86efac; background: #f0fdf4; }
.validation-card.validation-wrong   { border-color: #fdba74; background: #fff7ed; }

.validation-item { text-align: center; padding: 8px 4px; }
.validation-label {
  font-size: 12px; color: var(--text-secondary);
  letter-spacing: 0.5px; margin-bottom: 8px;
}
.validation-value {
  font-size: 20px; font-weight: 600;
  margin-bottom: 4px;
}
.validation-sub { font-size: 12px; color: var(--text-tertiary, #94a3b8); }

.validation-arrow {
  display: flex; flex-direction: column;
  align-items: center; justify-content: center; gap: 8px;
}
.validation-verdict {
  font-size: 16px; font-weight: 600;
}
.text-warn { color: #f97316; }
</style>
