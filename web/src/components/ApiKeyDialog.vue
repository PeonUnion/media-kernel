<script setup lang="ts">
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

const props = defineProps<{
  visible: boolean
  hasKey: boolean
}>()

const emit = defineEmits<{
  close: []
  saved: [key: string]
  cleared: []
}>()

const apiKey = ref('')
const showKey = ref(false)

watch(() => props.visible, (val) => {
  if (val) {
    apiKey.value = ''
    showKey.value = false
  }
})

function handleSave() {
  const trimmed = apiKey.value.trim()
  if (!trimmed) {
    ElMessage.warning('请输入 API Key')
    return
  }
  emit('saved', trimmed)
  emit('close')
}

function handleClear() {
  emit('cleared')
  emit('close')
}
</script>

<template>
  <el-dialog
    :model-value="visible"
    title="API Key 设置"
    width="420px"
    :close-on-click-modal="false"
    @close="emit('close')"
  >
    <div class="py-2">
      <p class="text-sm text-gray-500 mb-4">
        输入管理员生成的 API Key 以进行资源搜索和内容生成。
      </p>

      <el-input
        v-model="apiKey"
        :type="showKey ? 'text' : 'password'"
        placeholder="输入你的 API Key"
        size="large"
      >
        <template #suffix>
          <el-button link @click="showKey = !showKey">
            {{ showKey ? '隐藏' : '显示' }}
          </el-button>
        </template>
      </el-input>
    </div>

    <template #footer>
      <div class="flex justify-between">
        <el-button v-if="hasKey" type="danger" text @click="handleClear">
          清除 Key
        </el-button>
        <div class="flex gap-3 ml-auto">
          <el-button @click="emit('close')">取消</el-button>
          <el-button type="primary" @click="handleSave">保存</el-button>
        </div>
      </div>
    </template>
  </el-dialog>
</template>
