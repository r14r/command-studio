<script setup>
import { computed, ref, watch, nextTick } from 'vue'
import { parseAnsi } from '../utils/ansi.mjs'
const props = defineProps({ output: { type: String, default: '' } })
const segments = computed(() => parseAnsi(props.output || 'Ready'))
const terminal = ref(null)
watch(() => props.output, async () => {
  const el = terminal.value
  const follow = el && el.scrollHeight - el.scrollTop - el.clientHeight < 48
  await nextTick()
  if (follow && terminal.value) terminal.value.scrollTop = terminal.value.scrollHeight
})
</script>

<template>
  <pre ref="terminal" class="whitespace-pre-wrap break-all min-h-48 max-h-96 overflow-auto text-sm bg-slate-950 text-slate-100 p-4 rounded"><span v-for="(segment, index) in segments" :key="index" :style="segment.style">{{ segment.text }}</span></pre>
</template>
