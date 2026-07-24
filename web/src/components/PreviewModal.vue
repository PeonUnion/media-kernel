<script setup lang="ts">
import { watch } from 'vue'
import { getMediaUrl } from '@/types'
import type { ResourceItem } from '@/types'

const props = defineProps<{
  visible: boolean
  item: ResourceItem | null
}>()

const emit = defineEmits<{
  close: []
}>()

watch(() => props.visible, (val) => {
  if (val) {
    document.body.style.overflow = 'hidden'
  } else {
    document.body.style.overflow = ''
  }
})
</script>

<template>
  <Teleport to="body">
    <Transition name="preview">
      <div
        v-if="visible && item"
        class="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm"
        @click.self="emit('close')"
      >
        <div class="relative bg-white rounded-2xl shadow-2xl max-w-4xl w-full mx-4 max-h-[90vh] overflow-auto">
          <!-- 关闭按钮 -->
          <button
            class="absolute top-4 right-4 z-10 w-8 h-8 flex items-center justify-center rounded-full bg-black/20 text-white hover:bg-black/40 transition-colors"
            @click="emit('close')"
          >
            ✕
          </button>

          <!-- 图片预览 -->
          <div v-if="item.file_ref.type === 'image'" class="flex items-center justify-center bg-gray-100 min-h-[300px]">
            <img
              :src="getMediaUrl(item.file_ref.type, item.file_ref.id)"
              :alt="item.title"
              class="max-w-full max-h-[70vh] object-contain"
            />
          </div>

          <!-- 音频预览 -->
          <div v-else-if="item.file_ref.type === 'audio'" class="p-8">
            <div class="bg-gradient-to-br from-purple-100 to-purple-200 rounded-2xl p-12 flex items-center justify-center mb-6">
              <svg class="w-24 h-24 text-purple-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5"
                  d="M9 19V6l12-3v13M9 19c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zm12-3c0 1.105-1.343 2-3 2s-3-.895-3-2 1.343-2 3-2 3 .895 3 2zM9 10l12-3" />
              </svg>
            </div>
            <audio
              :src="getMediaUrl(item.file_ref.type, item.file_ref.id)"
              controls
              class="w-full"
            ></audio>
          </div>

          <!-- 视频预览 -->
          <div v-else class="bg-black">
            <video
              :src="getMediaUrl(item.file_ref.type, item.file_ref.id)"
              controls
              class="w-full max-h-[70vh]"
            ></video>
          </div>

          <!-- 元信息 -->
          <div class="p-6">
            <h3 class="text-lg font-semibold text-gray-900 mb-2">{{ item.title || '无标题' }}</h3>
            <div class="grid grid-cols-2 gap-3 text-sm">
              <div>
                <span class="text-gray-400">ID</span>
                <p class="text-gray-700 font-mono text-xs mt-0.5">{{ item.file_ref.id }}</p>
              </div>
              <div>
                <span class="text-gray-400">类型</span>
                <p class="text-gray-700 mt-0.5">{{ item.file_ref.type }}</p>
              </div>
              <div v-if="item.source_id">
                <span class="text-gray-400">来源 ID</span>
                <p class="text-gray-700 mt-0.5">{{ item.source_id }}</p>
              </div>
            </div>

            <!-- 元数据 -->
            <div v-if="item.metadata && Object.keys(item.metadata).length > 0" class="mt-4 pt-4 border-t border-gray-100">
              <span class="text-sm text-gray-400">元数据</span>
              <pre class="mt-2 text-xs bg-gray-50 rounded-lg p-3 overflow-auto max-h-32 text-gray-600">{{ JSON.stringify(item.metadata, null, 2) }}</pre>
            </div>

            <!-- 操作按钮 -->
            <div class="mt-6 flex gap-3">
              <el-button type="primary" @click="emit('close')">关闭</el-button>
              <el-button
                tag="a"
                :href="getMediaUrl(item.file_ref.type, item.file_ref.id)"
                target="_blank"
              >
                在新标签页打开
              </el-button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
