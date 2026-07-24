<script setup lang="ts">
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { searchMedia } from '@/api/client'
import { MEDIA_TYPES } from '@/types'
import type { ResourceItem, ChannelOption, ParamDef } from '@/types'
import DynamicParams from './DynamicParams.vue'

const props = defineProps<{
  channels: ChannelOption[]
}>()

const emit = defineEmits<{
  result: [items: ResourceItem[], total: number]
}>()

const channel = ref('')
const mediaType = ref('image')
const query = ref('')
const page = ref(1)
const loading = ref(false)
const extraParams = ref<Record<string, any>>({})

// 当前渠道的自定义参数定义
const currentParams = computed<ParamDef[]>(() => {
  const ch = props.channels.find(c => c.name === channel.value)
  return ch?.params || []
})

function onExtraParamsChange(vals: Record<string, any>) {
  extraParams.value = vals
}

async function handleSearch() {
  if (!channel.value || !query.value) {
    ElMessage.warning('请填写渠道和关键词')
    return
  }
  loading.value = true
  try {
    const res = await searchMedia(channel.value, mediaType.value, query.value, page.value, 20, extraParams.value)
    emit('result', res.items, res.total)
    if (res.items.length === 0) {
      ElMessage.info('未找到匹配的资源')
    } else {
      ElMessage.success(`找到 ${res.total} 个资源`)
    }
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '搜索失败')
  } finally {
    loading.value = false
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter') handleSearch()
}
</script>

<template>
  <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-6 mb-6">
    <h2 class="text-lg font-semibold text-gray-800 mb-4">搜索多媒体资源</h2>
    <el-form label-width="80px" class="max-w-3xl">
      <el-row :gutter="16">
        <el-col :span="8">
          <el-form-item label="渠道">
            <el-select v-model="channel" class="w-full" placeholder="选择渠道" clearable filterable>
              <el-option
                v-for="ch in props.channels"
                :key="ch.name"
                :label="ch.label"
                :value="ch.name"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="6">
          <el-form-item label="类型">
            <el-select v-model="mediaType" class="w-full">
              <el-option
                v-for="t in MEDIA_TYPES"
                :key="t.value"
                :label="t.label"
                :value="t.value"
              />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="10">
          <el-form-item label="关键词">
            <el-input
              v-model="query"
              placeholder="输入搜索关键词..."
              clearable
              @keydown="handleKeydown"
            >
              <template #append>
                <el-button type="primary" :loading="loading" @click="handleSearch">
                  搜索
                </el-button>
              </template>
            </el-input>
          </el-form-item>
        </el-col>
      </el-row>

      <!-- 插件自定义参数 -->
      <DynamicParams
        v-if="currentParams.length > 0"
        :params="currentParams"
        @change="onExtraParamsChange"
      />
    </el-form>
  </div>
</template>
