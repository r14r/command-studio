<script setup lang="ts">
import { computed } from 'vue'
import type { Target, Run } from '../types'

const props = defineProps<{ selected: Target | null; run: Run | null }>()
// A single command already has its status in the card header.
const steps = computed(() => {
  if (!(props.run?.workflow || props.selected?.steps)) return []
  const planned = props.selected?.steps || []
  return (props.run?.steps || planned.map(step => ({
    id: step.id, status: 'pending', attempts: 0, duration: 0
  }))).map((step,index) => ({
    ...step,
    number: planned.some(item=>item.id===step.id)?planned.findIndex(item=>item.id===step.id)+1:index+1,
    label: planned.find(item => item.id === step.id)?.label || step.id
  }))
})
function icon(status: string) {
  switch (status) {
    case 'success': return 'i-lucide-check-circle'
    case 'failed': return 'i-lucide-x-circle'
    case 'running': return 'i-lucide-loader-circle'
    case 'cancelled': return 'i-lucide-ban'
    case 'skipped': return 'i-lucide-skip-forward'
    default: return 'i-lucide-circle'
  }
}
function tone(status: string) {
  return status === 'success' ? 'text-success' :
    status === 'failed' ? 'text-error' :
    status === 'running' ? 'text-primary animate-spin' : 'text-muted'
}
</script>

<template>
  <div v-if="steps.length" class="space-y-1.5" aria-label="Workflow steps">
    <div
      v-for="step in steps"
      :key="step.id"
      class="flex min-w-0 items-center gap-2 rounded-md border border-default px-3 py-2"
    >
      <UIcon :name="icon(step.status)" :class="['size-4 shrink-0', tone(step.status)]" aria-hidden="true"/>
      <span class="min-w-0 flex-[1_1_25%] truncate text-sm font-medium" :title="step.label">{{ step.number }}. {{ step.label }}</span>
      <template v-if="'progress' in step && step.progress">
        <span class="shrink-0 whitespace-nowrap text-xs tabular-nums text-muted">{{ step.progress.current }} / {{ step.progress.total }}</span>
        <span v-if="step.progress.message" class="min-w-0 flex-[0_1_25%] truncate text-xs text-muted" :title="step.progress.message">{{ step.progress.message }}</span>
        <UProgress
          v-if="step.progress.total > 0"
          :model-value="step.progress.current"
          :max="step.progress.total"
          :color="step.status === 'failed' ? 'error' : 'success'"
          size="sm"
          class="min-w-8 flex-[1_1_25%]"
          :aria-label="step.label + ' progress'"
        />
      </template>
      <span v-if="'error' in step && step.error" class="min-w-0 flex-1 truncate text-xs text-error" :title="step.error">{{ step.error }}</span>
      <span class="ml-auto shrink-0 whitespace-nowrap text-xs tabular-nums text-muted">
        {{ step.status }}<span v-if="step.duration > 0"> · {{ step.duration.toFixed(1) }}s</span>
      </span>
    </div>
  </div>
</template>
