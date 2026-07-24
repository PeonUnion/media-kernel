<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { generateMedia } from '@/api/client'
import { MEDIA_TYPES } from '@/types'
import type { ResourceItem, ChannelOption } from '@/types'

const props = defineProps<{
  channels: ChannelOption[]
}>()

const emit = defineEmits<{
  result: [items: ResourceItem[]]
}>()

const channel = ref('')
const mediaType = ref('image')
const prompt = ref('')
const size = ref('1024x1024')
const voice = ref('')
const duration = ref(5)
const loading = ref(false)
const showAdvanced = ref(false)

async function handleGenerate() {
  if (!channel.value || !prompt.value) {
    ElMessage.warning('请填写渠道和提示词')
    return
  }
  loading.value = true
  try {
    const params: Record<string, any> = {
      channel: channel.value,
      media_type: mediaType.value,
      query: prompt.value,
    }
    if (size.value) params.size = size.value
    if (voice.value) params.voice = voice.value
    if (duration.value > 0) params.duration = duration.value

    const res = await generateMedia(params as any)
    emit('result', res.items)
    if (res.items.length === 0) {
      ElMessage.info('生成完成，但未返回资源')
    } else {
      ElMessage.success(`成功生成 ${res.items.length} 个资源`)
    }
  } catch (err: any) {
    ElMessage.error(err?.response?.data?.error || '生成失败')
  } finally {
    loading.value = false
  }
}

function handleKeydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) handleGenerate()
}
</script>

<template>
  <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-6 mb-6">
    <h2 class="text-lg font-semibold text-gray-800 mb-4">AI 生成多媒体内容</h2>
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
      </el-row>

      <el-form-item label="提示词">
        <el-input
          v-model="prompt"
          type="textarea"
          :rows="3"
          placeholder="描述你想生成的内容...（Ctrl+Enter 快速生成）"
          @keydown="handleKeydown"
        />
      </el-form-item>

      <el-form-item label=" ">
        <el-button type="primary" @click="showAdvanced = !showAdvanced" text>
          {{ showAdvanced ? '收起' : '展开' }}高级参数
        </el-button>
      </el-form-item>

      <template v-if="showAdvanced">
        <el-row :gutter="16">
          <el-col :span="8">
            <el-form-item label="尺寸">
              <el-input v-model="size" placeholder="如 1024x1024" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="时长(秒)">
              <el-input-number v-model="duration" :min="1" :max="300" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="音色">
              <el-input v-model="voice" placeholder="语音类型" />
            </el-form-item>
          </el-col>
        </el-row>
      </template>

      <el-form-item label=" ">
        <el-button type="primary" :loading="loading" @click="handleGenerate" size="large">
          ✨ 生成
        </el-button>
        <span class="text-sm text-gray-400 ml-3">Ctrl+Enter 快速生成</span>
      </el-form-item>
    </el-form>
  </div>
</template>
