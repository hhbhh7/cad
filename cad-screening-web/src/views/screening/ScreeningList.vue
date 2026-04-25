<template>
  <div>
    <div class="page-header">
      <div>
        <h2>筛查记录</h2>
        <p class="sub">{{ listSub }}</p>
      </div>
      <el-button type="primary" size="large" @click="$router.push('/screenings/new')">
        <el-icon><Plus /></el-icon>新建筛查
      </el-button>
    </div>

    <el-alert
      v-if="patientIdFromQuery"
      type="info"
      show-icon
      :closable="false"
      style="margin-bottom:16px"
      :title="`当前筛选：患者 ID ${patientIdFromQuery} 的历史筛查`"
    >
      <el-button type="primary" link @click="clearPatientFilter">查看全部筛查</el-button>
    </el-alert>

    <el-card>
      <el-table
        :data="list"
        v-loading="loading"
        style="width:100%"
        :header-cell-style="{ background:'#f8fafc', color:'#64748b', fontWeight:600 }"
      >
        <el-table-column label="筛查编号" width="200">
          <template #default="{ row }">
            <span class="mono">{{ row.screening_no }}</span>
          </template>
        </el-table-column>
        <el-table-column label="患者ID" prop="patient_id" width="90" />
        <el-table-column label="状态" width="130">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small" effect="light">
              <el-icon v-if="row.status === 2" class="spin"><Loading /></el-icon>
              {{ statusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="CAD 概率" width="120">
          <template #default="{ row }">
            <template v-if="row.cad_probability != null">
              <el-progress
                :percentage="Math.round(row.cad_probability * 100)"
                :color="probColor(row.cad_probability)"
                :show-text="false"
                style="width:60px;display:inline-flex"
              />
              <span :style="{ color: probColor(row.cad_probability), fontWeight:600, marginLeft:'6px', fontSize:'13px' }">
                {{ (row.cad_probability * 100).toFixed(1) }}%
              </span>
            </template>
            <span v-else class="text-muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="结论" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.cad_result != null" :type="row.cad_result === 1 ? 'danger' : 'success'" size="small">
              {{ row.cad_result === 1 ? '疑似冠心病' : '未见异常' }}
            </el-tag>
            <span v-else class="text-muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="筛查日期" width="130">
          <template #default="{ row }">
            <span class="text-muted">{{ (row.created_at || '').slice(0,10) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="$router.push(`/screenings/${row.id}`)">
              查看详情
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        @current-change="load"
      />
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchScreenings } from '@/api/screening'

const route = useRoute()
const router = useRouter()

const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)

const patientIdFromQuery = computed(() => {
  const q = route.query.patient_id
  if (q === undefined || q === null || q === '') return ''
  return String(q)
})

const listSub = computed(() => {
  if (patientIdFromQuery.value) {
    return '当前为该患者的历史筛查记录（仍受本院/本人数据范围限制）'
  }
  return '查看冠心病筛查历史与 AI 分析结果；医生/技师仅可见本人负责或本院患者范围内的记录'
})

const statusMap = { 0: '待完善资料', 1: '资料已完善', 2: '算法处理中', 3: '已出结果', 4: '已审核', 5: '已生成报告' }
const statusTypeMap = { 0: 'info', 1: '', 2: 'warning', 3: 'success', 4: 'success', 5: 'success' }

function statusText(s) { return statusMap[s] ?? s }
function statusType(s) { return statusTypeMap[s] ?? 'info' }
function probColor(p) {
  if (p >= 0.65) return '#dc2626'
  if (p >= 0.35) return '#d97706'
  return '#16a34a'
}

function clearPatientFilter() {
  router.push({ path: '/screenings', query: {} })
}

async function load() {
  loading.value = true
  try {
    const params = { page: page.value, page_size: pageSize.value }
    if (patientIdFromQuery.value) {
      params.patient_id = patientIdFromQuery.value
    }
    const data = await fetchScreenings(params)
    list.value = data.list || []
    total.value = data.total || 0
  } catch { /* */ }
  finally { loading.value = false }
}

watch(patientIdFromQuery, () => {
  page.value = 1
  load()
})

onMounted(load)
</script>

<style scoped>
.sub { font-size: 13px; color: #6b7280; margin: 4px 0 0; }
.mono { font-family: monospace; font-size: 13px; }
.text-muted { color: #9ca3af; font-size: 13px; }
.spin { animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
</style>
