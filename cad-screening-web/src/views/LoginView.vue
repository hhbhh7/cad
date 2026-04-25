<template>
  <div class="login-root">
    <!-- 左侧品牌区 -->
    <div class="brand">
      <div class="brand-inner">
        <div class="brand-mark">
          <svg viewBox="0 0 48 48" fill="none" xmlns="http://www.w3.org/2000/svg" width="44" height="44">
            <path d="M10 24 Q17 10 24 24 Q31 38 38 24" stroke="currentColor" stroke-width="2.4" fill="none" stroke-linecap="round"/>
            <circle cx="24" cy="24" r="3" fill="currentColor" />
          </svg>
          <span class="brand-name">CAD Screening</span>
        </div>

        <div class="brand-copy">
          <h1>多模态冠心病<br />智能筛查系统</h1>
          <p>整合眼底 OCT / OCTA 影像与 45 项临床指标，<br />提供可解释的心血管风险评估。</p>
        </div>

        <div class="brand-stats">
          <div class="stat">
            <div class="stat-num">0.91</div>
            <div class="stat-label">AUC</div>
          </div>
          <div class="stat-divider"></div>
          <div class="stat">
            <div class="stat-num">45</div>
            <div class="stat-label">临床指标</div>
          </div>
          <div class="stat-divider"></div>
          <div class="stat">
            <div class="stat-num">6</div>
            <div class="stat-label">影像模态</div>
          </div>
        </div>
      </div>

      <div class="brand-footer">© 2026 CAD Screening · 毕业设计</div>
    </div>

    <!-- 右侧登录区 -->
    <div class="form-side">
      <div class="form-box">
        <div class="form-header">
          <h2>欢迎回来</h2>
          <p>请登录以继续使用系统</p>
        </div>

        <el-form :model="form" @submit.prevent="onSubmit" label-position="top">
          <el-form-item label="用户名">
            <el-input
              v-model="form.username"
              size="large"
              prefix-icon="User"
              placeholder="请输入用户名"
              autocomplete="username"
            />
          </el-form-item>
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              size="large"
              type="password"
              show-password
              prefix-icon="Lock"
              placeholder="请输入密码"
              autocomplete="current-password"
            />
          </el-form-item>
          <el-button
            type="primary"
            native-type="submit"
            size="large"
            :loading="loading"
            class="submit-btn"
          >
            登录
          </el-button>
        </el-form>

        <p class="hint">
          默认账号 <code>admin</code> / <code>admin123</code>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { login } from '@/api/auth'
import { useUserStore } from '@/store/user'

const router = useRouter()
const route = useRoute()
const store = useUserStore()
const loading = ref(false)
const form = reactive({ username: 'admin', password: 'admin123' })

async function onSubmit() {
  loading.value = true
  try {
    const data = await login({
      username: form.username,
      password: form.password,
    })
    store.setAuth(data.token, data.user)
    ElMessage.success('登录成功')
    router.push(route.query.redirect || '/dashboard')
  } catch {
    /* handled by request.js */
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-root {
  display: flex;
  min-height: 100vh;
  background: var(--bg-page);
}

/* ── 左侧品牌（去渐变，改为深色纯色 + 留白） ── */
.brand {
  flex: 1;
  background: var(--gray-900);
  color: #fff;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 56px 64px;
  position: relative;
  overflow: hidden;
}

/* 背景柔和装饰光圈（极低调） */
.brand::before {
  content: '';
  position: absolute;
  top: -120px;
  right: -120px;
  width: 400px;
  height: 400px;
  background: radial-gradient(circle, rgba(37,99,235,0.18), transparent 70%);
  pointer-events: none;
}
.brand::after {
  content: '';
  position: absolute;
  bottom: -160px;
  left: -160px;
  width: 500px;
  height: 500px;
  background: radial-gradient(circle, rgba(14,165,233,0.12), transparent 70%);
  pointer-events: none;
}

.brand-inner {
  position: relative;
  z-index: 1;
  max-width: 440px;
}

.brand-mark {
  display: flex;
  align-items: center;
  gap: 12px;
  color: var(--brand);
  margin-bottom: 72px;
}

.brand-name {
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.01em;
  color: #e2e8f0;
}

.brand-copy h1 {
  font-size: 36px;
  font-weight: 600;
  line-height: 1.25;
  margin: 0 0 20px;
  color: #fff;
  letter-spacing: -0.02em;
}

.brand-copy p {
  font-size: 15px;
  line-height: 1.7;
  color: rgba(255, 255, 255, 0.64);
  margin-bottom: 48px;
}

/* 数据小展板：替代之前的 emoji 徽章 */
.brand-stats {
  display: flex;
  align-items: center;
  gap: 28px;
  padding: 24px 28px;
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 14px;
  backdrop-filter: blur(8px);
}

.stat {
  display: flex;
  flex-direction: column;
}

.stat-num {
  font-size: 24px;
  font-weight: 600;
  color: #fff;
  letter-spacing: -0.02em;
  font-feature-settings: 'tnum' 1;
}

.stat-label {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.5);
  margin-top: 4px;
}

.stat-divider {
  width: 1px;
  height: 32px;
  background: rgba(255, 255, 255, 0.12);
}

.brand-footer {
  position: relative;
  z-index: 1;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.32);
}

/* ── 右侧登录（简洁白色卡片） ── */
.form-side {
  width: 480px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #fff;
  padding: 48px;
}

.form-box {
  width: 100%;
  max-width: 360px;
}

.form-header {
  margin-bottom: 32px;
}

.form-header h2 {
  font-size: 26px;
  font-weight: 600;
  color: var(--text-primary);
  margin: 0 0 8px;
  letter-spacing: -0.01em;
}

.form-header p {
  font-size: 14px;
  color: var(--text-secondary);
  margin: 0;
}

.submit-btn {
  width: 100%;
  height: 44px;
  font-size: 15px;
  letter-spacing: 0.02em;
  margin-top: 8px;
}

.hint {
  text-align: center;
  margin-top: 24px;
  font-size: 13px;
  color: var(--text-muted);
}

.hint code {
  background: var(--gray-100);
  border-radius: 4px;
  padding: 2px 6px;
  color: var(--gray-700);
  font-size: 12px;
  font-family: var(--font-mono);
  margin: 0 2px;
}

/* ── 小屏幕自适应 ── */
@media (max-width: 900px) {
  .brand { display: none; }
  .form-side { width: 100%; }
}
</style>
