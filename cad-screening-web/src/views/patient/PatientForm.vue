<template>
  <div>
    <div class="page-header">
      <div>
        <h2>{{ isEdit ? '编辑患者' : '录入新患者' }}</h2>
        <p class="sub">{{ isEdit ? '修改患者基础信息' : '填写患者基础信息并保存' }}</p>
      </div>
      <el-button @click="$router.back()"><el-icon><ArrowLeft /></el-icon>返回</el-button>
    </div>

    <el-row :gutter="20">
      <el-col :span="14">
        <el-card>
          <template #header>
            <div class="card-header-inner">
              <el-icon style="color:#2563eb"><UserFilled /></el-icon>
              <span>基本信息</span>
            </div>
          </template>
          <el-form :model="form" label-width="110px" label-position="left">
            <el-form-item label="患者编号" required>
              <el-input
                v-model="form.patient_no"
                :disabled="isEdit"
                placeholder="如：P20240001"
                size="large"
              />
            </el-form-item>
            <el-form-item label="姓名">
              <el-input v-model="form.name" placeholder="患者姓名" size="large" />
            </el-form-item>
            <el-form-item label="性别">
              <el-radio-group v-model="form.gender" size="large">
                <el-radio-button :label="1">♂ 男</el-radio-button>
                <el-radio-button :label="0">♀ 女</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="出生日期">
              <el-date-picker
                v-model="form.birth_date"
                type="date"
                value-format="YYYY-MM-DD"
                placeholder="选择出生日期"
                size="large"
                style="width:100%"
              />
            </el-form-item>
            <el-form-item label="身高 (cm)">
              <el-input-number
                v-model="form.height"
                :min="0"
                :max="300"
                :step="0.1"
                :precision="1"
                size="large"
                controls-position="right"
                style="width:100%"
              />
            </el-form-item>
            <el-form-item label="体重 (kg)">
              <el-input-number
                v-model="form.weight"
                :min="0"
                :max="500"
                :step="0.1"
                :precision="1"
                size="large"
                controls-position="right"
                style="width:100%"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" size="large" :loading="saving" @click="save" style="min-width:120px">
                <el-icon><Check /></el-icon>保存信息
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :span="10">
        <!-- 实时计算提示 -->
        <el-card>
          <template #header>
            <div class="card-header-inner">
              <el-icon style="color:#16a34a"><DataAnalysis /></el-icon>
              <span>自动计算</span>
            </div>
          </template>
          <div class="calc-item">
            <div class="calc-label">年龄</div>
            <div class="calc-value">{{ age ?? '—' }} <small>岁</small></div>
          </div>
          <div class="calc-item" style="margin-top:16px">
            <div class="calc-label">BMI</div>
            <div class="calc-value">{{ bmi ?? '—' }}</div>
            <div class="calc-note" v-if="bmi">{{ bmiCategory }}</div>
          </div>
        </el-card>
        <el-alert
          style="margin-top:16px"
          title="温馨提示"
          description="年龄和 BMI 由系统根据出生日期、身高体重实时计算，无需手动填写。"
          type="info"
          show-icon
          :closable="false"
        />
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { createPatient, fetchPatient, updatePatient } from '@/api/patient'

const route = useRoute()
const router = useRouter()
const id = computed(() => route.params.id)
const isEdit = computed(() => !!id.value)

const form = reactive({ patient_no: '', name: '', gender: 1, birth_date: '', height: null, weight: null })
const saving = ref(false)

const age = computed(() => {
  if (!form.birth_date) return null
  const birth = new Date(form.birth_date)
  const now = new Date()
  let y = now.getFullYear() - birth.getFullYear()
  if (now.getMonth() < birth.getMonth() || (now.getMonth() === birth.getMonth() && now.getDate() < birth.getDate())) y--
  return y
})

const bmi = computed(() => {
  if (!form.height || !form.weight || form.height === 0) return null
  return (form.weight / ((form.height / 100) ** 2)).toFixed(1)
})

const bmiCategory = computed(() => {
  const b = parseFloat(bmi.value)
  if (b < 18.5) return '偏瘦'
  if (b < 24) return '正常'
  if (b < 28) return '超重'
  return '肥胖'
})

function toPayload() {
  const p = { ...form }
  if (p.birth_date) p.birth_date = `${p.birth_date}T00:00:00Z`
  return p
}

async function save() {
  if (!form.patient_no) { ElMessage.warning('请填写患者编号'); return }
  saving.value = true
  try {
    isEdit.value ? await updatePatient(id.value, toPayload()) : await createPatient(toPayload())
    ElMessage.success('保存成功')
    router.push('/patients')
  } catch { /* */ }
  finally { saving.value = false }
}

onMounted(async () => {
  if (!isEdit.value) return
  try {
    const d = await fetchPatient(id.value)
    form.patient_no = d.patient_no
    form.name = d.name || ''
    form.gender = d.gender
    if (d.birth_date) form.birth_date = d.birth_date.slice(0, 10)
    form.height = d.height
    form.weight = d.weight
  } catch { /* */ }
})
</script>

<style scoped>
.sub { font-size: 13px; color: #6b7280; margin: 4px 0 0; }
.card-header-inner { display: flex; align-items: center; gap: 8px; font-weight: 600; }

.calc-item { padding: 8px 0; }
.calc-label { font-size: 12px; color: #9ca3af; margin-bottom: 4px; }
.calc-value { font-size: 28px; font-weight: 700; color: #111827; }
.calc-value small { font-size: 14px; font-weight: 400; color: #6b7280; }
.calc-note { font-size: 13px; color: #16a34a; font-weight: 500; margin-top: 2px; }
</style>
