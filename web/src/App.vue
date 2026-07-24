<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { checkHealth, setApiKey, clearAuth, setToken, fetchChannels } from '@/api/client'
import LoginPage from '@/components/LoginPage.vue'
import SearchPanel from '@/components/SearchPanel.vue'
import GeneratePanel from '@/components/GeneratePanel.vue'
import ResultGrid from '@/components/ResultGrid.vue'
import PreviewModal from '@/components/PreviewModal.vue'
import ApiKeyDialog from '@/components/ApiKeyDialog.vue'
import type { ResourceItem, ChannelOption } from '@/types'

// 认证状态
const isLoggedIn = ref(false)

// 主界面状态
const activeTab = ref('search')
const healthVersion = ref('')
const channels = ref<ChannelOption[]>([])
const apiKeyDialogVisible = ref(false)
const apiKeySet = ref(false)

const searchResults = ref<ResourceItem[]>([])
const generateResults = ref<ResourceItem[]>([])
const searchTotal = ref(0)
const generateTotal = ref(0)

const previewItem = ref<ResourceItem | null>(null)
const previewVisible = ref(false)

onMounted(async () => {
  const savedToken = localStorage.getItem('media_kernel_token')
  if (savedToken) {
    setToken(savedToken)
    isLoggedIn.value = true
    // 恢复登录后加载渠道列表
    try {
      const res = await fetchChannels()
      channels.value = res.channels
    } catch { /* 忽略 */ }
  }
  const savedKey = localStorage.getItem('media_kernel_api_key')
  if (savedKey) {
    setApiKey(savedKey)
    apiKeySet.value = true
  }
  try {
    const health = await checkHealth()
    healthVersion.value = health.version
  } catch {
    healthVersion.value = 'unknown'
  }
})

function onLoggedIn(token: string) {
  localStorage.setItem('media_kernel_token', token)
  isLoggedIn.value = true
  fetchChannels()
    .then(res => { channels.value = res.channels })
    .catch(() => {})
}

function onLogout() {
  clearAuth()
  localStorage.removeItem('media_kernel_token')
  localStorage.removeItem('media_kernel_api_key')
  isLoggedIn.value = false
  apiKeySet.value = false
  searchResults.value = []
  generateResults.value = []
  ElMessage.info('已退出登录')
}

function onSearchResult(items: ResourceItem[], total: number) {
  searchResults.value = items
  searchTotal.value = total
}

function onGenerateResult(items: ResourceItem[]) {
  generateResults.value = items
  generateTotal.value = items.length
}

function openPreview(item: ResourceItem) {
  previewItem.value = item
  previewVisible.value = true
}

function openApiKeyDialog() {
  apiKeyDialogVisible.value = true
}

function onApiKeySaved(key: string) {
  setApiKey(key)
  localStorage.setItem('media_kernel_api_key', key)
  apiKeySet.value = true
  ElMessage.success('API Key 已设置')
}

function onApiKeyCleared() {
  localStorage.removeItem('media_kernel_api_key')
  apiKeySet.value = false
  ElMessage.info('API Key 已清除')
}
</script>

<template>
  <LoginPage
    v-if="!isLoggedIn"
    @logged-in="onLoggedIn"
  />

  <div v-else class="min-h-screen bg-gray-50">
    <header class="bg-white shadow-sm border-b border-gray-200">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <div class="flex items-center gap-3">
            <svg class="w-8 h-8 text-blue-600" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M9 18V5l12-2v13" />
              <circle cx="6" cy="18" r="3" />
              <circle cx="18" cy="16" r="3" />
            </svg>
            <h1 class="text-xl font-bold text-gray-900">Media Kernel</h1>
            <span v-if="healthVersion" class="px-2 py-0.5 text-xs bg-blue-100 text-blue-700 rounded-full">v{{ healthVersion }}</span>
          </div>
          <div class="flex items-center gap-4">
            <el-tag v-if="apiKeySet" type="success" size="small" effect="plain" round>API Key 已配置</el-tag>
            <el-button size="small" @click="openApiKeyDialog">{{ apiKeySet ? '更换 Key' : '设置 API Key' }}</el-button>
            <el-button size="small" type="danger" plain @click="onLogout">退出</el-button>
          </div>
        </div>
      </div>
    </header>

    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <el-tabs v-model="activeTab" class="mb-6">
        <el-tab-pane label="🔍 搜索资源" name="search" />
        <el-tab-pane label="✨ 生成内容" name="generate" />
      </el-tabs>

      <SearchPanel v-if="activeTab === 'search'" :channels="channels" @result="onSearchResult" />
      <GeneratePanel v-if="activeTab === 'generate'" :channels="channels" @result="onGenerateResult" />
      <ResultGrid v-if="activeTab === 'search' && searchResults.length > 0" :items="searchResults" :total="searchTotal" title="搜索结果" @preview="openPreview" />
      <ResultGrid v-if="activeTab === 'generate' && generateResults.length > 0" :items="generateResults" :total="generateTotal" title="生成结果" @preview="openPreview" />
    </main>

    <PreviewModal :visible="previewVisible" :item="previewItem" @close="previewVisible = false" />
    <ApiKeyDialog :visible="apiKeyDialogVisible" :has-key="apiKeySet" @close="apiKeyDialogVisible = false" @saved="onApiKeySaved" @cleared="onApiKeyCleared" />
  </div>
</template>
