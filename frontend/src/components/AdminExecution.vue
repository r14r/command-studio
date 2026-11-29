<script setup lang="ts">
import {ref,onMounted,onBeforeUnmount,watch} from 'vue'
import type {Target,Run,Param} from '../types'
import WorkflowGraph from './WorkflowGraph.vue'
import ExecutionSteps from './ExecutionSteps.vue'
import ParameterFields from './ParameterFields.vue'
import AnsiOutput from './AnsiOutput.vue'
const props=defineProps<{id:string;revision:string;disabled:boolean}>()
const emit=defineEmits<{busy:[value:boolean]}>()
const target=ref<Target|null>(null),run=ref<Run|null>(null),params=ref<Param[]>([]),values=ref<Record<string,string>>({}),busy=ref(false),loading=ref(false),uploading=ref(false),error=ref('')
const expanded=ref(true)
const layout=ref<'header'|'column'|'start'>('header'),display=ref<'compact'|'details'>('compact')
try{const l=localStorage.getItem('studio.parameterLayout');if(l==='column'||l==='start')layout.value=l;if(localStorage.getItem('studio.workflowGraphMode')==='details')display.value='details'}catch{}
watch(layout,v=>{try{localStorage.setItem('studio.parameterLayout',v)}catch{}})
watch(display,v=>{try{localStorage.setItem('studio.workflowGraphMode',v)}catch{}})
watch([busy,uploading],()=>emit('busy',busy.value||uploading.value))
let controller:AbortController|undefined
const headers={'Content-Type':'application/json','X-Studio-Request':'1'}
function request(action:string,signal?:AbortSignal){return fetch('/api/editor/execution/'+action,{method:'POST',headers,signal,body:JSON.stringify({id:props.id,revision:props.revision,values:values.value})})}
async function json(action:string){const r=await request(action);const j=await r.json();if(!r.ok)throw Error(j.error||r.statusText);return j}
async function refresh(){if(loading.value||busy.value)return;loading.value=true;error.value='';try{const resolved=await json('parameters');params.value=Array.isArray(resolved)?resolved:[];for(const p of params.value)if(!(p.name in values.value))values.value[p.name]=p.default||''}catch(e){error.value=String(e)}finally{loading.value=false}}
async function load(){try{target.value=await json('target');const initial=target.value?.parameters;params.value=Array.isArray(initial)?initial:[];values.value=Object.fromEntries(params.value.map(p=>[p.name,p.default||'']));await refresh()}catch(e){error.value=String(e)}}
async function execute(){if(busy.value||loading.value||uploading.value||props.disabled)return;expanded.value=true;busy.value=true;error.value='';run.value=null;controller=new AbortController();try{const r=await request('run',controller.signal);if(!r.ok||!r.body)throw Error(await r.text());const reader=r.body.getReader(),decoder=new TextDecoder();let pending='';function consume(line:string){if(!line.trim())return;const e=JSON.parse(line);if(e.error)throw Error(e.error);if(e.run)run.value=e.run}while(true){const {value,done}=await reader.read();if(done)break;pending+=decoder.decode(value,{stream:true});const lines=pending.split('\n');pending=lines.pop()||'';lines.forEach(consume)}consume(pending+decoder.decode());if(!run.value||run.value.status==='running')throw Error('Missing final execution result')}catch(e){error.value=controller?.signal.aborted?'Cancellation requested':String(e);if(controller?.signal.aborted&&run.value?.status==='running'){run.value={...run.value,status:'cancelling'}}}finally{busy.value=false;controller=undefined}}
onMounted(load);watch(()=>props.revision,()=>{if(!busy.value)void load()});onBeforeUnmount(()=>controller?.abort())
</script>
<template><UCard><template #header><div class="flex items-center justify-between gap-2"><button type="button" class="flex items-center gap-2 font-semibold" :aria-expanded="expanded" aria-controls="admin-execution-content" @click="expanded=!expanded"><UIcon :name="expanded?'i-lucide-chevron-down':'i-lucide-chevron-right'" class="size-4"/>Execution</button><div class="flex gap-2 items-center"><span class="text-sm">{{run?.status||'Ready'}}</span><UButton v-if="busy" color="error" variant="outline" @click="controller?.abort()">Cancel</UButton><UButton v-else :disabled="disabled||loading||uploading||!target" @click="execute">Run</UButton></div></div></template><div v-show="expanded" id="admin-execution-content" class="space-y-3"><p class="text-xs text-muted">Runs the saved workflow. Save edits before running.</p><UAlert v-if="error" :title="error" color="error"/><ParameterFields v-if="layout==='header'&&params.length" v-model:values="values" :params="params" :busy="busy||disabled||uploading" :loading="loading" @refresh="refresh" @uploading="uploading=$event"/><WorkflowGraph v-model:mode="display" v-model:layout="layout" v-model:values="values" :upload-in-progress="uploading" :params="params" :busy="busy||disabled||uploading" :loading="loading" :selected="target" :run="run" @refresh="refresh" @uploading="uploading=$event"/><ExecutionSteps :selected="target" :run="run"/><AnsiOutput v-if="run" :output="run.output" :running="busy"/></div></UCard></template>
