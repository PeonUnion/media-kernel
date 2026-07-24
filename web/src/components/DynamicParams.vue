<script setup lang="ts">
import { ref, watch } from 'vue'
import type { ParamDef } from '@/types'

const props = defineProps<{
  params: ParamDef[]
}>()

const emit = defineEmits<{
  change: [values: Record<string, any>]
}>()

const values = ref<Record<string, any>>({})

// 初始化默认值
watch(() => props.params, (defs) => {
  const v: Record<string, any> = {}
  for (const d of defs) {
    v[d.name] = d.default ?? (d.type === 'boolean' ? false : d.type === 'number' ? 0 : '')
  }
  values.value = v
  emit('change', v)
}, { immediate: true })

function onUpdate() {
  emit('change', { ...values.value })
}
</script>

<template>
  <div v-if="params.length > 0" class="space-y-3">
    <el-divider content-position="left">高级参数</el-divider>
    <el-row :gutter="16">
      <el-col v-for="p in params" :key="p.name" :span="8">
        <el-form-item :label="p.label" v-if="p.type === 'string' || p.type === 'text'">
          <el-input v-model="values[p.name]" :placeholder="p.description" clearable @change="onUpdate" />
        </el-form-item>
        <el-form-item :label="p.label" v-else-if="p.type === 'number'">
          <el-input-number v-model="values[p.name]" :placeholder="p.description" @change="onUpdate" />
        </el-form-item>
        <el-form-item :label="p.label" v-else-if="p.type === 'boolean'">
          <el-switch v-model="values[p.name]" @change="onUpdate" />
        </el-form-item>
        <el-form-item :label="p.label" v-else-if="p.type === 'select'">
          <el-select v-model="values[p.name]" class="w-full" clearable @change="onUpdate">
            <el-option v-for="o in p.options" :key="o" :label="o" :value="o" />
          </el-select>
        </el-form-item>
      </el-col>
    </el-row>
  </div>
</template>
