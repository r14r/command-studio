<script setup lang="ts">
import type { Target, Param, Run } from '../types'

defineProps<{ selected: Target | null; params: Param[]; busy: boolean; loading: boolean; run: Run | null; canCancel: boolean; cancelling: boolean }>()
const values = defineModel<Record<string, string>>('values', { required: true })
const emit = defineEmits<{ execute: [resume: boolean]; cancel: []; refresh: [] }>()

function updateValue(name: string, value: unknown) {
  values.value = { ...values.value, [name]: String(value ?? '') }
}
function updateChoice(name: string, value: unknown) {
  updateValue(name, value)
  emit('refresh')
}
function choices(p: Param) {
  return p.choices ?? (p.options || []).map(value => ({ label: value, value }))
}
</script>

<template>
  <form v-if="selected" class="min-w-0" @submit.prevent="emit('execute', false)">
    <UCard
      class="min-w-0"
      :ui="{ header: 'p-3 sm:px-4 sm:py-3', body: 'p-3 sm:px-4 sm:py-3' }"
    >
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
          <div class="min-w-0 flex-1 basis-48">
            <h2 class="text-lg font-semibold leading-tight break-words">{{ selected.label }}</h2>
            <p v-if="selected.description" class="mt-0.5 text-sm leading-snug text-muted break-words">
              {{ selected.description }}
            </p>
            <p class="mt-0.5 text-xs text-muted break-words">
              {{ selected.steps ? 'Workflow' : (selected.application || 'Command') }} · {{ selected.id }}
            </p>
          </div>
          <div class="flex shrink-0 flex-wrap items-center gap-2">
            <UButton type="submit" size="sm" icon="i-lucide-play" :disabled="busy || loading">Run</UButton>
            <UIcon v-if="busy" name="i-lucide-loader-circle" class="size-4 animate-spin" aria-label="Running"/>
            <UButton v-if="busy && canCancel" type="button" size="sm" color="error" variant="outline" :loading="cancelling" :disabled="cancelling" @click="emit('cancel')">{{ cancelling ? 'Cancelling…' : 'Cancel' }}</UButton>
            <UButton v-if="run?.workflow && ['failed', 'cancelled', 'interrupted'].includes(run.status)"
              type="button" size="sm" variant="outline" :disabled="busy || loading" @click="emit('execute', true)">Resume</UButton>
          </div>
        </div>
      </template>

      <template v-if="params.length" #default>
      <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2 xl:grid-cols-3 items-start">
        <template v-for="p in params" :key="p.name">
          <div v-if="p.type === 'checkbox'" class="min-w-0 flex items-center sm:pt-6">
            <UCheckbox
              :model-value="values[p.name] === 'true'"
              :label="p.label || p.name"
              :description="p.description || undefined"
              :disabled="busy || loading"
              size="sm"
              @update:model-value="v => updateChoice(p.name, v === true)"
            />
          </div>
          <UFormField v-else :label="p.label || p.name" :description="p.description || undefined"
            :required="p.required" size="sm" class="min-w-0">
            <USelect
              v-if="p.type === 'select' || p.provider || p.options?.length"
              :model-value="values[p.name]"
              :items="choices(p)"
              size="sm"
              class="w-full"
              :disabled="busy || loading"
              @update:model-value="v => updateChoice(p.name, v)"
            />
            <UInput
              v-else
              :model-value="values[p.name]"
              :type="p.type === 'password' ? 'password' : p.type === 'number' ? 'number' : 'text'"
              size="sm"
              class="w-full"
              :disabled="busy"
              @update:model-value="v => updateValue(p.name, v)"
              @change="emit('refresh')"
            />
          </UFormField>
        </template>
      </div>
      </template>
    </UCard>
  </form>
  <UCard v-else :ui="{ body: 'p-3 sm:p-4' }">
    <p class="text-sm text-muted">Select a command or workflow.</p>
  </UCard>
</template>
