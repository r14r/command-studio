<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import AnsiOutput from './components/AnsiOutput.vue'
import { api as $fetch } from './services/api'
import type { Target, Param, Run } from './types'
import ProfileMenu from './components/ProfileMenu.vue'
import Sidebar from './components/Sidebar.vue'
import CommandForm from './components/CommandForm.vue'
import ExecutionSteps from './components/ExecutionSteps.vue'
import WorkflowGraph from './components/WorkflowGraph.vue'
import HistoryView from './views/HistoryView.vue'
import ExplorerView from './views/ExplorerView.vue'
const headers={'X-Studio-Request':'1','Content-Type':'application/json'}
const projectTitle=ref('')
const sidebarOpen=ref(true)
const layout=ref<'header'|'column'|'start'>('header'), display=ref<'compact'|'details'>('compact'), uploading=ref(false)
try{const l=localStorage.getItem('studio.parameterLayout');if(l==='column'||l==='start')layout.value=l;if(localStorage.getItem('studio.workflowGraphMode')==='details')display.value='details'}catch{}
watch(layout,v=>{try{localStorage.setItem('studio.parameterLayout',v)}catch{}})
watch(display,v=>{try{localStorage.setItem('studio.workflowGraphMode',v)}catch{}})
async function navigate(target:string){if(uploading.value)return;if(target==='admin'){try{await $fetch('/api/admin',{method:'POST',headers,body:{}})}catch(e){message.value=String(e)};return}if(target==='files'){await browse();return}view.value=target;if(target==='history')await loadHistory()}
function toggleSidebar(){sidebarOpen.value=!sidebarOpen.value}
async function loadProjectTitle(){try{const p=await $fetch<{title:string}>('/api/project');projectTitle.value=p.title;document.title=p.title}catch(e){message.value=String(e)}}
const commands=ref<Target[]>([]), workflows=ref<Target[]>([])
async function loadCatalog(){try{[commands.value,workflows.value]=await Promise.all([$fetch<Target[]>('/api/commands'),$fetch<Target[]>('/api/workflows')])}catch(e){message.value=String(e)}}
const selected=ref<Target|null>(null), values=ref<Record<string,string>>({}), params=ref<Param[]>([]), run=ref<Run|null>(null), history=ref<Run[]>([]), message=ref(''), query=ref(''), loading=ref(false), starting=ref(false), view=ref('commands')
const busy=computed(()=>starting.value||run.value?.status==='running')
const parameterLayout=computed(()=>selected.value?.steps?layout.value:'header')
const items=computed(()=>[...(workflows.value||[]),...(commands.value||[])].filter(c=>(c.label+' '+c.id).toLowerCase().includes(query.value.toLowerCase())))
const cancelling=ref(false), activeRunID=ref('')
let request=0;let stream:EventSource|undefined;let reconnect:ReturnType<typeof setTimeout>|undefined
function stopStream(){stream?.close();stream=undefined;if(reconnect)clearTimeout(reconnect);reconnect=undefined}
async function refreshParams(){if(!selected.value)return;const target=selected.value,id=++request;loading.value=true;try{const result=await $fetch<Param[]|null>('/api/parameters',{method:'POST',headers,body:{id:target.id,workflow:!!target.steps,values:values.value}});if(id!==request)return;params.value=result||[];for(const p of params.value){if((p.provider||p.type==='select')&&values.value[p.name]&&!p.options?.includes(values.value[p.name]))values.value[p.name]=''}}catch(e){if(id===request)message.value=String(e)}finally{if(id===request)loading.value=false}}
async function choose(c:Target){if(busy.value||uploading.value)return;stopStream();view.value='commands';selected.value=c;run.value=null;message.value='';params.value=c.parameters||[];values.value=Object.fromEntries(params.value.map(p=>[p.name,p.default||'']));await refreshParams()}
function watchRun(id:string){
 activeRunID.value=id
 stopStream()
 const source=new EventSource('/api/events?'+new URLSearchParams({id}))
 stream=source
 source.addEventListener('run',event=>{
  if(stream!==source)return
  try{run.value=JSON.parse(event.data) as Run;starting.value=false
   if(run.value.status!=='running'){cancelling.value=false;activeRunID.value='';stopStream();void loadHistory()}
  }catch(e){message.value=String(e)}
 })
 source.onerror=()=>{
  if(stream!==source)return
  source.close();stream=undefined
  reconnect=setTimeout(async()=>{
   try{run.value=await $fetch<Run>('/api/run',{query:{id}});starting.value=false
    if(run.value.status==='running')watchRun(id);else {cancelling.value=false;activeRunID.value='';void loadHistory()}
   }catch(e){message.value=String(e);watchRun(id)}
  },1500)
 }
}
async function execute(resume=false){if(!selected.value||busy.value||loading.value||uploading.value)return;const previousID=resume?run.value?.id:'';starting.value=true;message.value='';run.value=null;try{const result=await $fetch<{id:string}>('/api/run',{method:'POST',headers,body:{id:selected.value.id,workflow:!!selected.value.steps,values:values.value,confirmed:true,resume:previousID}});watchRun(result.id)}catch(e){message.value=String(e)}finally{if(!stream)starting.value=false}}
async function restore(r:Run){if(busy.value||uploading.value)return;const target=[...commands.value,...workflows.value].find(x=>x.id===r.target&&!!x.steps===r.workflow);if(!target){message.value='Target no longer available';return}await choose(target);run.value=r;if(r.status==='running')watchRun(r.id)}
async function cancel(){
 const id=activeRunID.value||run.value?.id
 if(!id||cancelling.value)return
 cancelling.value=true;message.value=''
 try{await $fetch('/api/cancel',{method:'POST',headers,body:{id}})}
 catch(e){cancelling.value=false;message.value=String(e)}
}
async function loadHistory(){try{history.value=await $fetch<Run[]>('/api/runs')}catch(e){message.value=String(e)}}
const filePath=ref('.'),files=ref<{name:string;directory:boolean;path:string}[]>([]),fileContent=ref(''),openPath=ref(''),fileRevision=ref('')
async function browse(path='.'){view.value='files';message.value='';try{files.value=await $fetch('/api/files',{query:{path},headers});filePath.value=path;openPath.value='';fileContent.value=''}catch(e){message.value=String(e)}}
async function openFile(path:string){try{const r=await $fetch<{content:string;revision:string}>('/api/file',{query:{path},headers});openPath.value=path;fileContent.value=r.content;fileRevision.value=r.revision}catch(e){message.value=String(e)}}
async function saveFile(){try{const r=await $fetch<{revision:string}>('/api/file',{method:'POST',headers,body:{path:openPath.value,revision:fileRevision.value,content:fileContent.value}});fileRevision.value=r.revision;message.value='Saved'}catch(e){message.value=String(e)}}
onMounted(()=>{void loadProjectTitle();void loadCatalog();void loadHistory()});onBeforeUnmount(stopStream)
</script>
<template>
<UApp><div class="min-h-screen flex flex-col bg-default">
<header class="flex items-center justify-between border-b border-default px-6 py-4"><div class="flex min-w-0 items-center gap-3"><UButton icon="i-lucide-menu" color="neutral" variant="ghost" :aria-label="sidebarOpen ? 'Collapse sidebar' : 'Expand sidebar'" :aria-expanded="sidebarOpen" aria-controls="command-sidebar" :title="sidebarOpen ? 'Collapse sidebar' : 'Expand sidebar'" data-testid="sidebar-toggle" @click="toggleSidebar"/><h1 class="truncate text-xl font-semibold">{{ projectTitle }}</h1></div><ProfileMenu :uploading="uploading" v-model:layout="layout" v-model:display="display" @navigate="navigate"/></header>
<div class="grid min-w-0 flex-1" :class="sidebarOpen ? 'md:grid-cols-[280px_minmax(0,1fr)]' : 'grid-cols-[minmax(0,1fr)]'"><Sidebar v-show="sidebarOpen" id="command-sidebar" v-model:query="query" :items="items" :selected="selected" :busy="busy||uploading" @choose="choose"/>
<main class="min-w-0 p-3 sm:p-4 space-y-3"><UAlert v-if="message" :title="message" color="error"/>
<template v-if="view==='commands'">
<CommandForm :show-parameters="parameterLayout==='header'" :uploading="uploading" @uploading="uploading=$event" v-model:values="values" :selected="selected" :params="params" :busy="busy" :loading="loading" :run="run" :can-cancel="!!activeRunID" :cancelling="cancelling" @execute="execute" @cancel="cancel" @refresh="refreshParams"/>
<UCard v-if="selected || run" class="min-w-0" :ui="{ header: 'p-3 sm:px-4 sm:py-2', body: 'p-3 sm:p-4' }">
  <template #header>
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h2 class="font-semibold text-base">Execution</h2>
      <UBadge
        variant="soft"
        :color="run?.status==='success'?'success':run?.status==='failed'?'error':run?.status==='running'||starting?'primary':'neutral'"
        data-testid="execution-status"
        role="status"
      >{{ cancelling ? 'Cancelling' : starting ? 'Starting' : (run?.status || 'Ready') }}</UBadge>
    </div>
  </template>
  <div class="min-w-0 space-y-3">
    <WorkflowGraph v-model:mode="display" v-model:values="values" v-model:layout="layout" :upload-in-progress="uploading" :params="params" :busy="busy||uploading" :loading="loading" :selected="selected" :run="run" @refresh="refreshParams" @uploading="uploading=$event"/>
    <ExecutionSteps :selected="selected" :run="run"/>
    <AnsiOutput :output="run?.output || ''" :running="busy"/>
    <p v-if="run?.error" class="text-sm text-error break-words">{{ run.error }}</p>
  </div>
</UCard>
</template>
<HistoryView v-else-if="view==='history'" :history="history" @restore="restore"/>
<ExplorerView v-else v-model:content="fileContent" :file-path="filePath" :files="files" :open-path="openPath" @browse="browse" @open="openFile" @save="saveFile"/>
</main></div></div></UApp>
</template>
