<script setup>
import { computed, ref, watch, nextTick } from 'vue'
import { parseAnsi } from '../utils/ansi.mjs'
const props = defineProps({ output: { type: String, default: '' }, running: { type: Boolean, default: false } })
const segments = computed(() => parseAnsi(props.output || (props.running ? 'Waiting for output…' : 'Ready')))
const terminal = ref(null)
watch(() => props.output, async () => {
  const el = terminal.value
  const follow = el && el.scrollHeight - el.scrollTop - el.clientHeight < 48
  await nextTick()
  if (follow && terminal.value) terminal.value.scrollTop = terminal.value.scrollHeight
})
</script>

<template>
  <pre ref="terminal" aria-label="Execution output" tabindex="0" class="min-w-0 w-full min-h-56 max-h-[60vh] overflow-auto whitespace-pre-wrap break-words rounded-lg border border-slate-800 bg-slate-950 p-4 font-mono text-sm leading-relaxed text-slate-100"><span v-for="(segment, index) in segments" :key="index" :style="segment.style">{{ segment.text }}</span></pre>
</template>
