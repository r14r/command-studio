<script setup lang="ts">
import { computed, useId, ref, watch } from 'vue'
import type { Target, Run } from '../types'
import { workflowLayout } from '../utils/workflow-layout.mjs'

const props = defineProps<{ selected: Target | null; run: Run | null }>()
const marker = 'workflow-arrow-' + useId().replace(/[^a-zA-Z0-9_-]/g, '-')
const results = computed(() => new Map((props.run?.steps || []).map(s => [s.id, s])))
const running = computed(() => new Set((props.run?.steps || []).filter(s=>s.status==='running').map(s=>s.id)))
const mode = ref<'compact' | 'details'>('compact')
try {
  if (localStorage.getItem('studio.workflowGraphMode') === 'details') mode.value = 'details'
} catch { /* storage may be unavailable */ }
watch(mode, value => {
  hovered.value = null
  try { localStorage.setItem('studio.workflowGraphMode', value) } catch { /* optional preference */ }
})
const graph = computed(() => {
  if (!props.selected?.steps?.length) return null
  try { return workflowLayout(props.selected.steps, props.selected.parallel, running.value, mode.value) }
  catch { return null }
})
const hovered=ref<string|null>(null)
function status(id: string) { return results.value.get(id)?.status || 'pending' }
watch(()=>props.selected?.id,()=>{hovered.value=null})
watch(()=>props.run?.id,()=>{hovered.value=null})
watch(()=>hovered.value?status(hovered.value):'',(next,previous)=>{
  if(previous==='running'&&next!=='running')hovered.value=null
})
function icon(state: string) {
  return ({ success:'i-lucide-check', failed:'i-lucide-x', running:'i-lucide-loader-circle', cancelled:'i-lucide-ban', skipped:'i-lucide-skip-forward', blocked:'i-lucide-lock', interrupted:'i-lucide-alert-circle' } as Record<string,string>)[state] || ''
}
function tone(state: string) {
  return state === 'success' ? 'text-success border-success' :
    state === 'failed' ? 'text-error border-error' :
    state === 'running' ? 'text-primary border-primary' :
    ['cancelled','blocked','interrupted'].includes(state) ? 'text-warning border-warning' : 'text-muted border-default'
}
function progress(id: string) { const p=results.value.get(id)?.progress; return p && p.total>0 ? Math.min(100, Math.max(0, p.current/p.total*100)) : 0 }
function duration(id: string) { const s=results.value.get(id); return s && s.duration>0 ? s.duration.toFixed(1)+'s' : '—' }
</script>

<template>
  <div v-if="graph" class="min-w-0 rounded-md border border-default bg-default" data-testid="workflow-graph" aria-label="Workflow dependency diagram">
    <div class="flex justify-end px-3 pt-2">
      <select v-model="mode" class="rounded-md border border-default bg-default text-default text-xs px-2 py-1 cursor-pointer" aria-label="Diagramm-Modus" data-testid="workflow-graph-mode">
        <option value="compact">Kompakt</option>
        <option value="details">Details</option>
      </select>
    </div>
    <div class="overflow-x-auto min-w-0">
    <div class="relative" :style="{width:graph.width+'px',height:graph.height+'px'}">
      <svg :width="graph.width" :height="graph.height" class="absolute inset-0 pointer-events-none text-muted" aria-hidden="true">
        <defs><marker :id="marker" markerWidth="7" markerHeight="7" refX="6" refY="3" orient="auto" markerUnits="strokeWidth"><path d="M0 0 L6 3 L0 6 Z" fill="currentColor"/></marker></defs>
        <path v-for="edge in graph.edges" :key="edge.from+'-'+edge.to" :d="edge.path" fill="none" stroke="currentColor" stroke-width="1.5" :marker-end="'url(#'+marker+')'"/>
      </svg>
      <div v-for="node in graph.nodes" :key="node.id" class="absolute" :style="{left:node.x+'px',top:node.y+'px',width:node.width+'px',height:node.height+'px'}">
        <UPopover :open="hovered===node.id" @update:open="open=>{if(open)hovered=node.id;else if(hovered===node.id)hovered=null}" mode="hover" :open-delay="150" :close-delay="100" :content="{side:'top',align:'center',sideOffset:6}">
          <button type="button" class="w-full h-full border bg-default focus-visible:outline-2 focus-visible:outline-primary" :class="[tone(status(node.id)),mode==='details'||status(node.id)==='running'?'rounded-md flex flex-col gap-1 px-2 py-1.5':'rounded-full flex items-center justify-center']" :data-step-id="node.id" :data-step-number="node.number" :data-status="status(node.id)" :aria-label="node.number+'. '+(node.label||node.id)+': '+status(node.id)" @focus="hovered=node.id" @blur="hovered===node.id&&(hovered=null)" @keydown.esc.stop="hovered=null">
            <template v-if="mode==='details'||status(node.id)==='running'">
              <div class="flex items-center gap-1.5 w-full min-w-0">
                <UIcon :name="icon(status(node.id))||'i-lucide-circle'" :class="['size-3.5 shrink-0',status(node.id)==='running'?'animate-spin':'']" aria-hidden="true"/>
                <span class="truncate text-xs font-medium text-default">{{ node.number }}. {{ node.label || node.id }}</span>
              </div>
              <span class="text-xs tabular-nums">{{ status(node.id) }}<template v-if="results.get(node.id)?.duration"> · {{ duration(node.id) }}</template></span>
              <div v-if="status(node.id)==='running'||(results.get(node.id)?.progress?.total||0)>0" class="flex items-center gap-1 w-full mt-auto">
                <UProgress :model-value="(results.get(node.id)?.progress?.total||0)>0?progress(node.id):undefined" size="xs" :color="status(node.id)==='success'?'success':status(node.id)==='failed'?'error':'primary'" class="flex-1" :aria-label="'Step '+node.number+' progress'"/>
                <span v-if="results.get(node.id)?.progress" class="text-xs tabular-nums">{{ results.get(node.id)?.progress?.current }}/{{ results.get(node.id)?.progress?.total }}</span>
              </div>
            </template>
            <UIcon v-else-if="icon(status(node.id))" :name="icon(status(node.id))" class="size-4" aria-hidden="true"/>
            <span v-else class="text-xs font-semibold tabular-nums">{{ node.number }}</span>
          </button>
          <template #content>
            <div class="p-3 w-64 space-y-2 text-sm" role="group" :aria-label="'Step '+node.number+' details'">
              <div class="font-semibold">{{ node.number }}. {{ node.label || node.id }}</div>
              <div class="text-xs text-muted break-all">{{ node.command }}</div>
              <div class="flex justify-between gap-2"><span>Status</span><span :class="tone(status(node.id))">{{ status(node.id) }}</span></div>
              <div class="flex justify-between gap-2"><span>Duration</span><span>{{ duration(node.id) }}</span></div>
              <div class="flex justify-between gap-2"><span>Attempts</span><span>{{ results.get(node.id)?.attempts || 0 }}</span></div>
              <div v-if="node.depends_on.length" class="text-xs text-muted break-words">Depends on: {{ node.depends_on.join(', ') }}</div>
              <div v-if="results.get(node.id)?.progress" class="space-y-1">
                <div class="text-xs">{{ results.get(node.id)?.progress?.current }} / {{ results.get(node.id)?.progress?.total }}</div>
                <UProgress v-if="(results.get(node.id)?.progress?.total||0)>0" :model-value="progress(node.id)" size="xs"/>
                <div class="text-xs break-words">{{ results.get(node.id)?.progress?.message }}</div>
              </div>
              <div v-if="results.get(node.id)?.error" class="text-xs text-error whitespace-pre-wrap break-words max-h-40 overflow-auto">{{ results.get(node.id)?.error }}</div>
            </div>
          </template>
        </UPopover>
      </div>
    </div>
    </div>
  </div>
</template>
