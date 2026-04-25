<template>
  <div>
    <div class="page-header">
      <div>
        <h2>患者管理</h2>
        <p class="sub">管理员可见全部患者；医生/技师仅可见本院患者或本人录入的患者</p>
      </div>
      <el-button type="primary" size="large" @click="$router.push('/patients/new')">
        <el-icon><Plus /></el-icon>新建患者
      </el-button>
    </div>

    <!-- 搜索栏 -->
    <el-card class="search-bar">
      <el-row :gutter="16" align="middle">
        <el-col :span="10">
          <el-input
            v-model="keyword"
            placeholder="搜索患者编号或姓名…"
            clearable
            size="large"
            prefix-icon="Search"
            @keyup.enter="load"
          />
        </el-col>
        <el-col :span="4">
          <el-button type="primary" size="large" style="width:100%" @click="load">查询</el-button>
        </el-col>
        <el-col :span="10" style="text-align:right">
          <el-tag type="info" effect="plain">共 {{ total }} 条记录</el-tag>
        </el-col>
      </el-row>
    </el-card>

    <!-- 表格 -->
    <el-card style="margin-top:16px">
      <el-table
        :data="list"
        v-loading="loading"
        style="width:100%"
        :header-cell-style="{ background:'#f8fafc', color:'#64748b', fontWeight:600 }"
      >
        <el-table-column prop="patient_no" label="患者编号" width="150">
          <template #default="{ row }">
            <el-tag type="info" effect="plain" style="font-family:monospace">{{ row.patient_no }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="姓名">
          <template #default="{ row }">
            <div class="cell-name">
              <el-avatar :size="28" :style="{ background: genderColor(row.gender), fontSize:'12px' }">
                {{ row.gender === 1 ? '♂' : '♀' }}
              </el-avatar>
              <span>{{ row.name || '（未填写）' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="性别" width="80">
          <template #default="{ row }">
            <el-tag :type="row.gender === 1 ? 'primary' : 'danger'" size="small" effect="light">
              {{ row.gender === 1 ? '男' : '女' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="录入时间" width="160">
          <template #default="{ row }">
            <span class="text-muted">{{ formatDate(row.created_at) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="320" fixed="right">
          <template #default="{ row }">
            <el-button
              type="primary"
              size="small"
              round
              @click="$router.push(`/screenings/new?patient_id=${row.id}`)"
            >
              <el-icon><Plus /></el-icon>发起筛查
            </el-button>
            <el-button
              size="small"
              round
              @click="$router.push({ path: '/screenings', query: { patient_id: String(row.id) } })"
            >
              <el-icon><Document /></el-icon>历史筛查
            </el-button>
            <el-button
              size="small"
              round
              @click="$router.push(`/patients/${row.id}/edit`)"
            >
              <el-icon><Edit /></el-icon>编辑
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="load"
      />
    </el-card>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { fetchPatients } from '@/api/patient'

const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const keyword = ref('')
const loading = ref(false)

function genderColor(g) { return g === 1 ? '#bfdbfe' : '#fce7f3' }

function formatDate(s) {
  if (!s) return '-'
  return s.slice(0, 10)
}

async function load() {
  loading.value = true
  try {
    const data = await fetchPatients({ page: page.value, page_size: pageSize.value, keyword: keyword.value })
    list.value = data.list || []
    total.value = data.total || 0
  } catch { /* */ }
  finally { loading.value = false }
}

onMounted(load)
</script>

<style scoped>
.sub { font-size: 13px; color: #6b7280; margin: 4px 0 0; }

.search-bar :deep(.el-card__body) { padding: 16px 20px; }

.cell-name {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: #374151;
}

.text-muted { color: #9ca3af; font-size: 13px; }
</style>
