<template>
  <div>
    <!-- 欢迎栏 -->
    <div class="welcome">
      <div>
        <h2 style="margin:0">{{ greeting }}，{{ store.user?.real_name || store.user?.username || '医生' }}</h2>
        <p class="sub">{{ store.user?.role === 1 ? '以下是系统今日运行概览' : '以下为您的数据范围内统计（本院 / 本人患者与相关筛查）' }}</p>
      </div>
      <el-button type="primary" @click="$router.push('/screenings/new')">
        <el-icon style="margin-right:4px"><Plus /></el-icon>新建筛查
      </el-button>
    </div>

    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stat-row">
      <el-col :span="6" v-for="item in statCards" :key="item.key">
        <div class="stat-card" :style="{ '--c': item.color, '--c2': item.color2 }">
          <div class="stat-icon-wrap">
            <el-icon class="stat-icon"><component :is="item.icon" /></el-icon>
          </div>
          <div class="stat-body">
            <div class="stat-label">{{ item.label }}</div>
            <div class="stat-value">{{ stats[item.key] ?? '-' }}</div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 快捷操作 -->
    <el-row :gutter="20" class="action-row">
      <el-col :span="8">
        <el-card class="action-card" shadow="hover" @click="$router.push('/patients/new')">
          <div class="action-inner">
            <div class="action-icon" style="background:#eff6ff">
              <el-icon style="color:#2563eb;font-size:22px"><UserFilled /></el-icon>
            </div>
            <div>
              <div class="action-title">录入新患者</div>
              <div class="action-desc">新增患者基础信息与病史</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="action-card" shadow="hover" @click="$router.push('/screenings/new')">
          <div class="action-inner">
            <div class="action-icon" style="background:#f0fdf4">
              <el-icon style="color:#16a34a;font-size:22px"><VideoCamera /></el-icon>
            </div>
            <div>
              <div class="action-title">发起筛查</div>
              <div class="action-desc">填写临床指标并上传眼底影像</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="action-card" shadow="hover" @click="$router.push('/screenings')">
          <div class="action-inner">
            <div class="action-icon" style="background:#fff7ed">
              <el-icon style="color:#ea580c;font-size:22px"><List /></el-icon>
            </div>
            <div>
              <div class="action-title">查看记录</div>
              <div class="action-desc">浏览所有筛查结果与报告</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 系统说明 -->
    <el-card class="info-card">
      <template #header>
        <div style="display:flex;align-items:center;gap:8px">
          <el-icon style="color:#2563eb"><InfoFilled /></el-icon>
          <span style="font-weight:600">关于本系统</span>
        </div>
      </template>
      <el-row :gutter="24">
        <el-col :span="8" v-for="item in infoItems" :key="item.label">
          <div class="info-item">
            <div class="info-label">{{ item.label }}</div>
            <div class="info-value">{{ item.value }}</div>
          </div>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive } from 'vue'
import { useUserStore } from '@/store/user'
import { fetchStats } from '@/api/dashboard'

const store = useUserStore()
const stats = reactive({})

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 6) return '深夜好'
  if (h < 12) return '早上好'
  if (h < 18) return '下午好'
  return '晚上好'
})

const statCards = [
  { key: 'patient_count', label: '患者总数', icon: 'User', color: '#2563eb', color2: '#dbeafe' },
  { key: 'screening_count', label: '筛查记录', icon: 'Document', color: '#7c3aed', color2: '#ede9fe' },
  { key: 'pending_analysis', label: '待出结果', icon: 'Loading', color: '#d97706', color2: '#fef3c7' },
  { key: 'with_result', label: '已完成', icon: 'CircleCheckFilled', color: '#16a34a', color2: '#dcfce7' },
]

const infoItems = [
  { label: '核心算法', value: 'ResNet34 + BiomedBERT 多模态融合' },
  { label: '数据模态', value: '眼底 OCT / OCTA / 投影图 + 45 项临床指标' },
  { label: '最优 AUC', value: '0.91（Top30 指标 + 图像）' },
]

onMounted(async () => {
  try {
    Object.assign(stats, await fetchStats())
  } catch { /* */ }
})
</script>

<style scoped>
.welcome {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 28px;
}
.welcome h2 {
  font-size: 22px !important;
  letter-spacing: -0.01em;
}
.sub {
  font-size: 13px;
  color: var(--text-secondary);
  margin: 6px 0 0;
}

/* 统计卡片：去渐变背景，改为主色小圆点 + 克制留白 */
.stat-row { margin-bottom: 24px; }

.stat-card {
  background: var(--bg-card);
  border-radius: var(--radius-lg);
  border: 1px solid var(--border);
  padding: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
  transition: box-shadow .15s ease, transform .15s ease;
}
.stat-card:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-1px);
}

.stat-icon-wrap {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md);
  background: var(--c2);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.stat-icon {
  font-size: 20px;
  color: var(--c);
}
.stat-label {
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 6px;
}
.stat-value {
  font-size: 28px;
  font-weight: 600;
  color: var(--text-primary);
  line-height: 1;
  letter-spacing: -0.02em;
  font-feature-settings: 'tnum' 1;
}

/* 快捷操作 */
.action-row { margin-bottom: 24px; }

.action-card {
  cursor: pointer;
  transition: transform .15s ease, box-shadow .15s ease;
}
.action-card:hover {
  transform: translateY(-1px);
}

.action-inner {
  display: flex;
  align-items: center;
  gap: 14px;
}

.action-icon {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.action-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 2px;
}
.action-desc {
  font-size: 12px;
  color: var(--text-muted);
}

/* 信息卡 */
.info-item { padding: 4px 0; }
.info-label {
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 4px;
}
.info-value {
  font-size: 14px;
  color: var(--text-primary);
  font-weight: 500;
}
</style>
