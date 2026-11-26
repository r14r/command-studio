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
  }))).map(step => ({
    ...step,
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
  <div v-if="steps.length" class="space-y-2" aria-label="Workflow steps">
    <div
      v-for="step in steps"
      :key="step.id"
      class="grid grid-cols-[20px_minmax(0,1fr)_auto] items-start gap-3 rounded-md border border-default px-3 py-2"
    >
      <UIcon :name="icon(step.status)" :class="['size-5 mt-0.5', tone(step.status)]" aria-hidden="true"/>
      <div class="min-w-0">
        <div class="text-sm font-medium break-words">{{ step.label }}</div>
        <template v-if="'progress' in step && step.progress">
          <div class="text-xs text-muted break-words">
            {{ step.progress.current }} / {{ step.progress.total }}
            <span v-if="step.progress.message"> · {{ step.progress.message }}</span>
          </div>
          <UProgress v-if="step.progress.total > 0" :model-value="step.progress.current" :max="step.progress.total" size="xs" class="mt-1.5"/>
        </template>
        <div v-if="'error' in step && step.error" class="text-xs text-error break-words">{{ step.error }}</div>
      </div>
      <div class="text-xs text-muted whitespace-nowrap pt-0.5">
        {{ step.status }}
        <span v-if="step.duration > 0"> · {{ step.duration.toFixed(1) }}s</span>
      </div>
    </div>
  </div>
</template>
