<template>
  <div>
    <div class="page-header">
      <div>
        <h2>用户管理</h2>
        <p class="sub">管理系统操作员账号，仅管理员可见</p>
      </div>
      <el-button type="primary" @click="openCreate">
        <el-icon><Plus /></el-icon>新建用户
      </el-button>
    </div>

    <!-- 搜索栏 -->
    <el-card class="search-card">
      <el-row :gutter="16" align="middle">
        <el-col :span="8">
          <el-input v-model="keyword" placeholder="搜索用户名或姓名…" clearable @change="load">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
        </el-col>
        <el-col :span="4">
          <el-button @click="load">查询</el-button>
        </el-col>
      </el-row>
    </el-card>

    <!-- 列表 -->
    <el-card>
      <el-table :data="list" stripe v-loading="loading" style="width:100%">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="用户名" min-width="120">
          <template #default="{ row }">
            <span class="mono">{{ row.username }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="real_name" label="姓名" min-width="100" />
        <el-table-column label="角色" width="110">
          <template #default="{ row }">
            <el-tag :type="roleTagType(row.role)" size="small" effect="light">
              {{ roleText(row.role) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="所属医院" min-width="160">
          <template #default="{ row }">
            <span v-if="row.hospital_id">{{ hospitalName(row.hospital_id) }}</span>
            <span v-else class="text-muted">未分配</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="phone" label="手机号" min-width="130" />
        <el-table-column label="创建时间" min-width="160">
          <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="openEdit(row)">编辑</el-button>
            <el-button size="small" type="warning" @click="openResetPwd(row)">重置密码</el-button>
            <el-button
              size="small"
              :type="row.status === 1 ? 'danger' : 'success'"
              @click="toggleStatus(row)"
            >{{ row.status === 1 ? '禁用' : '启用' }}</el-button>
          </template>
        </el-table-column>
      </el-table>

      <el-pagination
        v-if="total > pageSize"
        style="margin-top:16px;justify-content:flex-end;display:flex"
        background
        layout="total, prev, pager, next"
        :total="total"
        :page-size="pageSize"
        :current-page="page"
        @current-change="onPageChange"
      />
    </el-card>

    <!-- 新建/编辑 弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? '编辑用户' : '新建用户'"
      width="480px"
      :close-on-click-modal="false"
    >
      <el-form :model="form" label-width="90px" style="margin-top:8px">
        <el-form-item label="用户名" required>
          <el-input v-model="form.username" :disabled="!!editingId" placeholder="登录用户名" />
        </el-form-item>
        <el-form-item v-if="!editingId" label="初始密码" required>
          <el-input v-model="form.password" type="password" show-password placeholder="至少6位" />
        </el-form-item>
        <el-form-item label="真实姓名">
          <el-input v-model="form.real_name" placeholder="可选" />
        </el-form-item>
        <el-form-item label="角色" required>
          <el-radio-group v-model="form.role">
            <el-radio-button :label="1">管理员</el-radio-button>
            <el-radio-button :label="2">医生</el-radio-button>
            <el-radio-button :label="3">影像技师</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="所属医院">
          <el-select
            v-model="form.hospital_id"
            placeholder="请选择医院"
            clearable
            filterable
            style="width:100%"
            :loading="hospitalsLoading"
          >
            <el-option
              v-for="h in hospitals"
              :key="h.id"
              :label="h.code ? `${h.name}（${h.code}）` : h.name"
              :value="h.id"
            />
          </el-select>
          <div style="font-size:12px;color:#9ca3af;margin-top:4px">
            医生/技师必须分配医院，否则登录后无法查看本院数据
          </div>
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" placeholder="可选" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submitForm">
          {{ editingId ? '保存修改' : '创建用户' }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 重置密码 弹窗 -->
    <el-dialog v-model="pwdDialogVisible" title="重置密码" width="380px" :close-on-click-modal="false">
      <el-form label-width="90px" style="margin-top:8px">
        <el-form-item label="新密码">
          <el-input v-model="newPassword" type="password" show-password placeholder="至少6位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwdDialogVisible = false">取消</el-button>
        <el-button type="warning" :loading="pwdSaving" @click="submitResetPwd">确认重置</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { fetchUsers, createUser, updateUser, deleteUser, resetUserPassword } from '@/api/user'
import { fetchLoginHospitals } from '@/api/auth'

const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 20
const keyword = ref('')
const loading = ref(false)

const hospitals = ref([])
const hospitalsLoading = ref(false)

const dialogVisible = ref(false)
const editingId = ref(null)
const saving = ref(false)
const form = ref(emptyForm())

const pwdDialogVisible = ref(false)
const pwdTargetId = ref(null)
const newPassword = ref('')
const pwdSaving = ref(false)

function emptyForm() {
  return { username: '', password: '', real_name: '', role: 2, hospital_id: null, phone: '' }
}

async function loadHospitals() {
  hospitalsLoading.value = true
  try {
    const data = await fetchLoginHospitals()
    hospitals.value = data.list || []
  } catch { /* */ } finally {
    hospitalsLoading.value = false
  }
}

function hospitalName(id) {
  const h = hospitals.value.find(x => x.id === id)
  return h ? h.name : `医院#${id}`
}

async function load() {
  loading.value = true
  try {
    const data = await fetchUsers({ page: page.value, page_size: pageSize, keyword: keyword.value })
    list.value = data.list || []
    total.value = data.total || 0
  } finally {
    loading.value = false
  }
}

function onPageChange(p) {
  page.value = p
  load()
}

function openCreate() {
  editingId.value = null
  form.value = emptyForm()
  dialogVisible.value = true
}

function openEdit(row) {
  editingId.value = row.id
  form.value = {
    username: row.username,
    password: '',
    real_name: row.real_name || '',
    role: row.role,
    hospital_id: row.hospital_id ?? null,
    phone: row.phone || '',
  }
  dialogVisible.value = true
}

async function submitForm() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateUser(editingId.value, {
        real_name: form.value.real_name || null,
        role: form.value.role,
        hospital_id: form.value.hospital_id ?? null,
        phone: form.value.phone || null,
      })
      ElMessage.success('用户信息已更新')
    } else {
      if (!form.value.username || !form.value.password) {
        ElMessage.warning('用户名和密码必填')
        return
      }
      await createUser({
        username: form.value.username,
        password: form.value.password,
        real_name: form.value.real_name || null,
        role: form.value.role,
        hospital_id: form.value.hospital_id ?? null,
        phone: form.value.phone || null,
      })
      ElMessage.success('用户创建成功')
    }
    dialogVisible.value = false
    load()
  } finally {
    saving.value = false
  }
}

function openResetPwd(row) {
  pwdTargetId.value = row.id
  newPassword.value = ''
  pwdDialogVisible.value = true
}

async function submitResetPwd() {
  if (!newPassword.value || newPassword.value.length < 6) {
    ElMessage.warning('密码长度不能少于6位')
    return
  }
  pwdSaving.value = true
  try {
    await resetUserPassword(pwdTargetId.value, newPassword.value)
    ElMessage.success('密码已重置')
    pwdDialogVisible.value = false
  } finally {
    pwdSaving.value = false
  }
}

async function toggleStatus(row) {
  const newStatus = row.status === 1 ? 0 : 1
  const action = newStatus === 0 ? '禁用' : '启用'
  try {
    await ElMessageBox.confirm(`确定要${action}用户「${row.username}」吗？`, '确认操作', {
      confirmButtonText: action,
      cancelButtonText: '取消',
      type: 'warning',
    })
    await updateUser(row.id, { status: newStatus })
    ElMessage.success(`已${action}`)
    load()
  } catch { /* 取消 */ }
}

// 工具函数
const roleTextMap = { 1: '管理员', 2: '医生', 3: '影像技师' }
const roleTagMap = { 1: 'danger', 2: 'primary', 3: 'success' }
function roleText(r) { return roleTextMap[r] ?? '未知' }
function roleTagType(r) { return roleTagMap[r] ?? 'info' }
function fmtTime(s) {
  if (!s) return '—'
  return new Date(s).toLocaleString('zh-CN', { hour12: false })
}

onMounted(() => {
  load()
  loadHospitals()
})
</script>

<style scoped>
.page-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 20px;
}
.page-header h2 { margin: 0; font-size: 20px; color: #111827; }
.sub { font-size: 13px; color: #6b7280; margin: 4px 0 0; }
.search-card { margin-bottom: 16px; }
.mono { font-family: monospace; }
.text-muted { color: #9ca3af; font-size: 13px; }
</style>
