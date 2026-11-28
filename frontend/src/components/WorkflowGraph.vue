<script setup lang="ts">
import { computed, useId } from 'vue'
import type { Target, Run } from '../types'
import { workflowLayout } from '../utils/workflow-layout.mjs'

const props = defineProps<{ selected: Target | null; run: Run | null }>()
const marker = 'workflow-arrow-' + useId().replace(/[^a-zA-Z0-9_-]/g, '-')
const graph = computed(() => {
  if (!props.selected?.steps?.length) return null
  try { return workflowLayout(props.selected.steps, props.selected.parallel) }
  catch { return null }
})
const results = computed(() => new Map((props.run?.steps || []).map(s => [s.id, s])))
function status(id: string) { return results.value.get(id)?.status || 'pending' }
function icon(state: string) {
  return ({ success:'i-lucide-check-circle', failed:'i-lucide-x-circle', running:'i-lucide-loader-circle', cancelled:'i-lucide-ban', skipped:'i-lucide-skip-forward', blocked:'i-lucide-lock' } as Record<string,string>)[state] || 'i-lucide-circle'
}
function tone(state: string) {
  return state === 'success' ? 'text-success border-success' :
    state === 'failed' ? 'text-error border-error' :
    state === 'running' ? 'text-primary border-primary' :
    state === 'cancelled' || state === 'blocked' ? 'text-warning border-warning' : 'text-muted border-default'
}
function progress(id: string) { const p=results.value.get(id)?.progress; return p && p.total>0 ? Math.min(100, Math.max(0, p.current/p.total*100)) : 0 }
function duration(id: string) { const s=results.value.get(id); return s && s.duration>0 ? ' · '+s.duration.toFixed(1)+'s' : '' }
</script>

<template>
  <div v-if="graph" class="min-w-0 overflow-x-auto rounded-md border border-default bg-default" data-testid="workflow-graph" aria-label="Workflow dependency diagram" tabindex="0">
    <div class="relative" :style="{width:graph.width+'px',height:graph.height+'px'}">
      <svg :width="graph.width" :height="graph.height" class="absolute inset-0 pointer-events-none text-muted" aria-hidden="true">
        <defs><marker :id="marker" markerWidth="7" markerHeight="7" refX="6" refY="3" orient="auto" markerUnits="strokeWidth"><path d="M0 0 L6 3 L0 6 Z" fill="currentColor"/></marker></defs>
        <path v-for="edge in graph.edges" :key="edge.from+'-'+edge.to" :d="edge.path" fill="none" stroke="currentColor" stroke-width="1.5" :marker-end="'url(#'+marker+')'"/>
      </svg>
      <div v-for="node in graph.nodes" :key="node.id" class="absolute rounded-md border bg-default p-2 flex flex-col gap-1 overflow-hidden" :class="tone(status(node.id))" :style="{left:node.x+'px',top:node.y+'px',width:node.width+'px',height:node.height+'px'}" :data-step-id="node.id" :data-status="status(node.id)" :aria-label="(node.label||node.id)+': '+status(node.id)" :title="[node.label||node.id,node.command,results.get(node.id)?.progress?.message,results.get(node.id)?.error].filter(Boolean).join(' — ')">
        <div class="flex items-center gap-1.5 min-w-0">
          <UIcon :name="icon(status(node.id))" :class="['size-4 shrink-0',status(node.id)==='running'?'animate-spin':'']" aria-hidden="true"/>
          <span class="truncate text-sm font-medium text-default">{{ node.label || node.id }}</span>
        </div>
        <div class="text-xs tabular-nums truncate">{{ status(node.id) }}{{ duration(node.id) }}</div>
        <div v-if="results.get(node.id)?.progress" class="mt-auto flex items-center gap-1 text-xs tabular-nums">
          <div class="h-1.5 flex-1 rounded-full bg-elevated overflow-hidden" aria-hidden="true"><div class="h-full bg-current rounded-full" :style="{width:progress(node.id)+'%'}"/></div>
          <span>{{ results.get(node.id)?.progress?.current }}/{{ results.get(node.id)?.progress?.total }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
