<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { login } from '@/api/client'

const emit = defineEmits<{
  loggedIn: [token: string]
}>()

const username = ref('')
const password = ref('')
const loading = ref(false)

async function handleLogin() {
  if (!username.value || !password.value) {
    ElMessage.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const res = await login(username.value, password.value)
    ElMessage.success(`欢迎回来，${res.username}！`)
    emit('loggedIn', res.token)
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') handleLogin()
}
</script>

<template>
  <div class="min-h-screen bg-gradient-to-br from-blue-50 via-white to-indigo-50 flex items-center justify-center p-4">
    <div class="w-full max-w-md">
      <!-- Logo -->
      <div class="text-center mb-8">
        <div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-blue-600 text-white mb-4">
          <svg class="w-8 h-8" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M9 18V5l12-2v13" />
            <circle cx="6" cy="18" r="3" />
            <circle cx="18" cy="16" r="3" />
          </svg>
        </div>
        <h1 class="text-2xl font-bold text-gray-900">Media Kernel</h1>
        <p class="text-sm text-gray-500 mt-1">多媒体资源插件化检索与生成系统</p>
      </div>

      <!-- 登录卡片 -->
      <div class="bg-white rounded-2xl shadow-lg border border-gray-100 p-8">
        <h2 class="text-lg font-semibold text-gray-800 mb-6">登录</h2>

        <el-form @keydown="handleKeydown" class="space-y-4">
          <el-form-item label="用户名">
            <el-input
              v-model="username"
              size="large"
              placeholder="请输入用户名"
              :prefix-icon="'User'"
            />
          </el-form-item>

          <el-form-item label="密码">
            <el-input
              v-model="password"
              type="password"
              size="large"
              placeholder="请输入密码"
              show-password
              :prefix-icon="'Lock'"
            />
          </el-form-item>

          <el-button
            type="primary"
            size="large"
            class="w-full mt-2"
            :loading="loading"
            @click="handleLogin"
          >
            登 录
          </el-button>
        </el-form>

        <p class="text-xs text-gray-400 text-center mt-6">
          首次启动时管理员密码已打印在服务端日志中
        </p>
      </div>
    </div>
  </div>
</template>
