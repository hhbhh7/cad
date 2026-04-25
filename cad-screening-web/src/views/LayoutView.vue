<template>
  <el-container class="layout">
    <!-- 侧边栏（浅色，Linear / Notion 风格） -->
    <el-aside class="aside" width="248px">
      <!-- Logo -->
      <div class="logo-area">
        <div class="logo-icon">
          <svg viewBox="0 0 32 32" fill="none" width="18" height="18">
            <path d="M6 16 Q11 7 16 16 Q21 25 26 16" stroke="currentColor" stroke-width="2.4" fill="none" stroke-linecap="round"/>
            <circle cx="16" cy="16" r="2.4" fill="currentColor" />
          </svg>
        </div>
        <div class="logo-text">
          <div class="logo-title">CAD Screening</div>
          <div class="logo-sub">冠心病智能筛查</div>
        </div>
      </div>

      <!-- 导航 -->
      <nav class="nav">
        <div class="nav-section-label">主要</div>
        <router-link to="/dashboard" class="nav-item" :class="{ active: active === '/dashboard' }">
          <el-icon><Odometer /></el-icon>
          <span>仪表盘</span>
        </router-link>
        <router-link to="/patients" class="nav-item" :class="{ active: active.startsWith('/patients') }">
          <el-icon><User /></el-icon>
          <span>患者管理</span>
        </router-link>
        <router-link to="/screenings" class="nav-item" :class="{ active: active.startsWith('/screenings') }">
          <el-icon><Document /></el-icon>
          <span>筛查记录</span>
        </router-link>

        <template v-if="store.user?.role === 1">
          <div class="nav-section-label">系统</div>
          <router-link to="/admin/users" class="nav-item" :class="{ active: active.startsWith('/admin/users') }">
            <el-icon><Setting /></el-icon>
            <span>用户管理</span>
          </router-link>
        </template>
      </nav>

      <!-- 用户信息 -->
      <div class="aside-footer">
        <div class="user-info">
          <el-avatar :size="32" class="user-avatar">
            {{ userInitial }}
          </el-avatar>
          <div class="user-text">
            <div class="user-name">{{ store.user?.real_name || store.user?.username || 'Admin' }}</div>
            <div class="user-role">{{ roleText }}</div>
          </div>
          <el-button text class="logout-btn" @click="logout" title="退出">
            <el-icon><SwitchButton /></el-icon>
          </el-button>
        </div>
      </div>
    </el-aside>

    <!-- 主体 -->
    <el-container class="main-wrap">
      <el-header class="top-bar">
        <div class="breadcrumb">
          <span class="bc-home" @click="$router.push('/dashboard')">
            <el-icon><HomeFilled /></el-icon>
          </span>
          <span class="bc-sep">/</span>
          <span class="bc-cur">{{ pageTitle }}</span>
        </div>
        <div class="top-actions">
          <el-button type="primary" size="default" @click="$router.push('/screenings/new')">
            <el-icon style="margin-right:4px"><Plus /></el-icon>新建筛查
          </el-button>
        </div>
      </el-header>
      <el-main class="main-content">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/store/user'

const route = useRoute()
const router = useRouter()
const store = useUserStore()

const active = computed(() => route.path)

const pageTitleMap = {
  '/dashboard': '仪表盘',
  '/patients': '患者管理',
  '/screenings': '筛查记录',
  '/admin/users': '用户管理',
}
const pageTitle = computed(() => {
  for (const [k, v] of Object.entries(pageTitleMap)) {
    if (active.value.startsWith(k)) return v
  }
  return '详情'
})

const roleMap = { 1: '管理员', 2: '医生', 3: '影像技师' }
const roleText = computed(() => roleMap[store.user?.role] ?? '用户')
const userInitial = computed(() => {
  const n = store.user?.real_name || store.user?.username || 'A'
  return n.charAt(0).toUpperCase()
})

function logout() {
  store.logout()
  router.push({ name: 'login' })
}
</script>

<style scoped>
.layout { min-height: 100vh; }

/* ────────────────────────────────────────────
 *  侧边栏：浅色 + 极细边框
 * ──────────────────────────────────────────── */
.aside {
  background: #fff;
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  position: fixed;
  top: 0;
  left: 0;
  height: 100vh;
  z-index: 100;
}

/* Logo 区 */
.logo-area {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 20px 24px;
}

.logo-icon {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  background: var(--brand);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
}

.logo-text { min-width: 0; }

.logo-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
  letter-spacing: -0.01em;
  line-height: 1.3;
}

.logo-sub {
  font-size: 11px;
  color: var(--text-muted);
  margin-top: 2px;
}

/* Section label */
.nav-section-label {
  font-size: 11px;
  font-weight: 500;
  color: var(--text-muted);
  letter-spacing: 0.04em;
  text-transform: uppercase;
  padding: 16px 20px 6px;
}

.nav {
  padding: 0 10px;
  flex: 1;
}

/* Nav item */
.nav-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: var(--radius-sm);
  margin-bottom: 1px;
  font-size: 14px;
  color: var(--gray-600);
  text-decoration: none;
  transition: background .12s ease, color .12s ease;
}

.nav-item:hover {
  background: var(--gray-50);
  color: var(--text-primary);
}

.nav-item.active {
  background: var(--brand-soft);
  color: var(--brand);
  font-weight: 500;
}

.nav-item.active .el-icon {
  color: var(--brand);
}

.nav-item .el-icon {
  font-size: 16px;
  color: var(--gray-500);
}

/* 底部用户 */
.aside-footer {
  padding: 12px 10px;
  border-top: 1px solid var(--border);
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px;
  border-radius: var(--radius-sm);
  transition: background .12s ease;
}

.user-info:hover {
  background: var(--gray-50);
}

.user-avatar {
  background: var(--brand) !important;
  color: #fff !important;
  font-size: 13px !important;
  font-weight: 600 !important;
}

.user-text { flex: 1; min-width: 0; }

.user-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-role {
  font-size: 11px;
  color: var(--text-muted);
  margin-top: 1px;
}

.logout-btn {
  color: var(--text-muted) !important;
  padding: 4px !important;
  min-height: unset !important;
}
.logout-btn:hover {
  color: var(--danger) !important;
  background: transparent !important;
}

/* ────────────────────────────────────────────
 *  主体
 * ──────────────────────────────────────────── */
.main-wrap {
  margin-left: 248px;
  flex-direction: column;
}

.top-bar {
  background: #fff;
  border-bottom: 1px solid var(--border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 32px !important;
  height: 60px !important;
  position: sticky;
  top: 0;
  z-index: 50;
}

.breadcrumb {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: var(--text-secondary);
}

.bc-home {
  display: inline-flex;
  align-items: center;
  color: var(--text-muted);
  cursor: pointer;
  transition: color .15s ease;
}
.bc-home:hover { color: var(--brand); }
.bc-sep { color: var(--gray-300); }
.bc-cur {
  color: var(--text-primary);
  font-weight: 500;
}

.top-actions { display: flex; gap: 8px; }

.main-content {
  padding: 32px !important;
  background: var(--bg-page);
  min-height: calc(100vh - 60px);
}
</style>
