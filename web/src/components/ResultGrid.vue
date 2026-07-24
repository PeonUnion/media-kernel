<script setup lang="ts">
import { ref, onMounted } from 'vue'
import type { ResourceItem } from '@/types'
import { getMediaUrl } from '@/types'

const props = defineProps<{
  items: ResourceItem[]
  total: number
  title: string
}>()

const emit = defineEmits<{
  preview: [item: ResourceItem]
}>()

// 渐进加载：每个图片延迟 index * 300ms 开始加载，避免 CDN 429
const loadedImages = ref<Set<number>>(new Set())

onMounted(() => {
  props.items.forEach((_, idx) => {
    setTimeout(() => {
      loadedImages.value = new Set([...loadedImages.value, idx])
    }, idx * 300)
  })
})

function isImage(item: ResourceItem): boolean {
  return item.file_ref.type === 'image'
}

function isAudio(item: ResourceItem): boolean {
  return item.file_ref.type === 'audio'
}

function isLoaded(idx: number): boolean {
  return loadedImages.value.has(idx)
}
</script>

<template>
  <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-6">
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-lg font-semibold text-gray-800">{{ title }}</h2>
      <el-tag type="info" effect="plain" size="small">
        共 {{ total }} 个
      </el-tag>
    </div>

    <div v-if="items.length === 0" class="text-center py-12 text-gray-400">
      <svg class="w-16 h-16 mx-auto mb-3 text-gray-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
          d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
      </svg>
      <p>暂无结果</p>
    </div>

    <div v-else class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
      <div
        v-for="(item, idx) in items"
        :key="item.file_ref.id"
        class="media-card bg-white rounded-lg border border-gray-200 overflow-hidden cursor-pointer"
        @click="emit('preview', item)"
      >
        <!-- 图片缩略图（渐进加载，压制 429） -->
        <div v-if="isImage(item)" class="aspect-square bg-gray-100 relative overflow-hidden">
          <img
            v-if="isLoaded(idx)"
            :src="getMediaUrl(item.file_ref.type, item.file_ref.id)"
            :alt="item.title"
            class="w-full h-full object-cover"
          />
          <div v-else class="w-full h-full flex items-center justify-center text-gray-300">
            <svg class="w-8 h-8 animate-pulse" fill="none" viewBox="0 0 24 24" stroke="currentColor">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
          </div>
        </div>

        <!-- 音频占位 -->
        <div v-else-if="isAudio(item)" class="aspect-square bg-gradient-to-br from-purple-50 to-purple-100 flex items-center justify-center">
          <svg class="w-16 h-16 text-purple-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
              d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12-3c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zM9 10l12-3" />
          </svg>
        </div>

        <!-- 视频占位 -->
        <div v-else class="aspect-square bg-gradient-to-br from-blue-50 to-blue-100 flex items-center justify-center">
          <svg class="w-16 h-16 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
              d="M15 10l4.553-2.276A1 1 0 0121 8.618v6.764a1 1 0 01-1.447.894L15 14M5 18h8a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z" />
          </svg>
        </div>

        <!-- 卡片底部 -->
        <div class="p-3">
          <p class="text-sm font-medium text-gray-800 truncate">{{ item.title || '无标题' }}</p>
          <p class="text-xs text-gray-400 mt-1 truncate">ID: {{ item.file_ref.id.slice(0, 8) }}...</p>
          <div class="flex items-center gap-2 mt-2">
            <el-tag :type="isImage(item) ? 'primary' : isAudio(item) ? 'warning' : 'success'" size="small" effect="plain">
              {{ item.file_ref.type }}
            </el-tag>
            <span v-if="item.source_id" class="text-xs text-gray-400 truncate">{{ item.source_id }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
