<script setup lang="ts">
import type { TreeItem } from '@nuxt/ui'
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import AnsiOutput from './components/AnsiOutput.vue'
import { api as $fetch } from './services/api'
type Choice={value:string;label:string}
type Param={name:string;label:string;description:string;type:string;default:string;required:boolean;options:string[]|null;choices?:Choice[];provider?:string}
type Target={id:string;label:string;description:string;group:string;application?:string;parameters:Param[]|null;steps?:{id:string;label:string;command:string}[]}
type Run={id:string;target:string;workflow:boolean;status:string;output:string;steps:{id:string;status:string;attempts:number;duration:number;error?:string;progress?:{current:number;total:number;message:string}}[]}
const headers={'X-Wizard-Request':'1','Content-Type':'application/json'}
const commands=ref<Target[]>([]), workflows=ref<Target[]>([])
async function loadCatalog(){try{[commands.value,workflows.value]=await Promise.all([$fetch<Target[]>('/api/commands'),$fetch<Target[]>('/api/workflows')])}catch(e){message.value=String(e)}}
const selected=ref<Target|null>(null), values=ref<Record<string,string>>({}), params=ref<Param[]>([]), run=ref<Run|null>(null), history=ref<Run[]>([]), message=ref(''), query=ref(''), loading=ref(false), starting=ref(false), view=ref('commands')
const busy=computed(()=>starting.value||run.value?.status==='running')
const items=computed(()=>[...(workflows.value||[]),...(commands.value||[])].filter(c=>(c.label+' '+c.id).toLowerCase().includes(query.value.toLowerCase())))
const groups=computed(()=>Object.entries(items.value.reduce<Record<string,Target[]>>((a,c)=>{(a[c.steps?'Workflows':c.group||'Commands']??=[]).push(c);return a},{})))
type NavigationItem = TreeItem & { id: string; target?: Target; children?: NavigationItem[] }
const targetKey = (c:Target) => (c.steps ? 'workflow:' : 'command:') + c.id
const getTreeKey = (item:TreeItem) => (item as NavigationItem).id
const treeItems = computed<NavigationItem[]>(()=>groups.value.map(([group,list])=>({
  id:'group:'+group,
  label:group,
  defaultExpanded:true,
  onSelect:(event:Event)=>event.preventDefault(),
  children:list.map(item=>({
    id:targetKey(item),
    label:item.label,
    target:item,
    disabled:busy.value,
    onSelect:(event:Event)=>{
      event.preventDefault()
      if(!busy.value) void choose(item)
    }
  }))
})))
const selectedTreeItem = computed(()=>selected.value ? treeItems.value.flatMap(g=>g.children||[]).find(i=>i.id===targetKey(selected.value!)) : undefined)
let request=0;let timer:ReturnType<typeof setTimeout>|undefined
async function refreshParams(){if(!selected.value)return;const target=selected.value,id=++request;loading.value=true;try{const result=await $fetch<Param[]|null>('/api/parameters',{method:'POST',headers,body:{id:target.id,workflow:!!target.steps,values:values.value}});if(id!==request)return;params.value=result||[];for(const p of params.value){if((p.provider||p.type==='select')&&values.value[p.name]&&!p.options?.includes(values.value[p.name]))values.value[p.name]=''}}catch(e){if(id===request)message.value=String(e)}finally{if(id===request)loading.value=false}}
async function choose(c:Target){if(busy.value)return;view.value='commands';selected.value=c;run.value=null;message.value='';params.value=c.parameters||[];values.value=Object.fromEntries(params.value.map(p=>[p.name,p.default||'']));await refreshParams()}
async function poll(id:string){try{run.value=await $fetch<Run>('/api/run',{query:{id}});if(run.value.status==='running')timer=setTimeout(()=>poll(id),500);else await loadHistory()}catch(e){message.value=String(e);timer=setTimeout(()=>poll(id),2000)}}
async function execute(resume=false){if(!selected.value||busy.value||loading.value)return;starting.value=true;message.value='';try{const result=await $fetch<{id:string}>('/api/run',{method:'POST',headers,body:{id:selected.value.id,workflow:!!selected.value.steps,values:values.value,confirmed:true,resume:resume?run.value?.id:''}});await poll(result.id)}catch(e){message.value=String(e)}finally{starting.value=false}}
async function restore(r:Run){const target=items.value.find(x=>x.id===r.target&&!!x.steps===r.workflow);if(!target){message.value='Target no longer available';return}await choose(target);run.value=r}
async function cancel(){if(run.value)await $fetch('/api/cancel',{method:'POST',headers,body:{id:run.value.id}})}
async function loadHistory(){try{history.value=await $fetch<Run[]>('/api/runs')}catch(e){message.value=String(e)}}
const filePath=ref('.'),files=ref<{name:string;directory:boolean;path:string}[]>([]),fileContent=ref(''),openPath=ref(''),fileRevision=ref('')
async function browse(path='.'){view.value='files';message.value='';try{files.value=await $fetch('/api/files',{query:{path},headers});filePath.value=path;openPath.value='';fileContent.value=''}catch(e){message.value=String(e)}}
async function openFile(path:string){try{const r=await $fetch<{content:string;revision:string}>('/api/file',{query:{path},headers});openPath.value=path;fileContent.value=r.content;fileRevision.value=r.revision}catch(e){message.value=String(e)}}
async function saveFile(){try{const r=await $fetch<{revision:string}>('/api/file',{method:'POST',headers,body:{path:openPath.value,revision:fileRevision.value,content:fileContent.value}});fileRevision.value=r.revision;message.value='Saved'}catch(e){message.value=String(e)}}
onMounted(()=>{void loadCatalog();void loadHistory()});onBeforeUnmount(()=>{if(timer)clearTimeout(timer)})
</script>
<template>
<UApp><div class="min-h-screen flex flex-col bg-default">
<header class="flex items-center justify-between border-b border-default px-6 py-4"><h1 class="text-xl font-semibold">Just Wizard</h1><div class="flex gap-2"><UButton variant="ghost" @click="view='commands'">Commands</UButton><UButton variant="ghost" @click="view='history';loadHistory()">History</UButton><UButton variant="ghost" @click="browse()">Explorer</UButton><UColorModeButton/></div></header>
<div class="grid md:grid-cols-[280px_1fr] flex-1"><aside class="border-r border-default p-4 space-y-4"><UInput v-model="query" placeholder="Search commands" icon="i-lucide-search" class="w-full"/><UTree :items="treeItems" :model-value="selectedTreeItem" :get-key="getTreeKey" color="primary" size="sm" aria-label="Commands and workflows" :ui="{linkLeadingIcon:'hidden'}"/><p v-if="!treeItems.length" class="text-sm text-muted">No matching commands.</p></aside>
<main class="p-6 space-y-5"><UAlert v-if="message" :title="message" color="error"/>
<template v-if="view==='commands'">
<UCard v-if="selected"><template #header><h2 class="text-lg font-semibold">{{selected.label}}</h2><p class="text-sm text-muted">{{selected.description}}</p><p class="text-xs text-muted">{{selected.application||'Workflow'}} · {{selected.id}}</p></template>
<form class="space-y-4" @submit.prevent="execute()"><UFormField v-for="p in params" :key="p.name" :label="p.label||p.name" :description="p.description" :required="p.required">
<USelect v-if="p.type==='select'||p.provider||p.options?.length" v-model="values[p.name]" :items="p.choices||p.options||[]" class="w-full" :disabled="busy||loading" @update:model-value="refreshParams"/>
<UCheckbox v-else-if="p.type==='checkbox'" :model-value="values[p.name]==='true'" @update:model-value="v=>{values[p.name]=String(v===true);refreshParams()}" :disabled="busy"/>
<UInput v-else v-model="values[p.name]" :type="p.type==='password'?'password':'text'" class="w-full" :disabled="busy" @change="refreshParams"/>
</UFormField><div class="flex items-center gap-3"><UButton type="submit" icon="i-lucide-play" :disabled="busy||loading">Run</UButton><UIcon v-if="busy" name="i-lucide-loader-circle" class="animate-spin size-5"/><UButton v-if="busy&&run" color="error" variant="outline" @click="cancel">Cancel</UButton><UButton v-if="run?.workflow&&['failed','cancelled','interrupted'].includes(run.status)" variant="outline" @click="execute(true)">Resume</UButton></div></form></UCard>
<UCard v-else><p class="text-muted">Select a command or workflow.</p></UCard>
<UCard v-if="selected?.steps||run"><template #header><h2 class="font-semibold">Execution steps · {{run?.status||'pending'}}</h2></template><div v-for="step in (run?.steps||selected?.steps||[])" :key="step.id" class="flex gap-3 items-center py-2 border-b border-default"><UIcon :name="'status' in step&&step.status==='success'?'i-lucide-check-circle':'i-lucide-circle'"/><span>{{step.id}}</span><span class="ml-auto text-sm text-muted">{{'status' in step?step.status:'pending'}}</span><div v-if="'progress' in step&&step.progress" class="text-sm">{{step.progress.current}} / {{step.progress.total}} {{step.progress.message}}</div></div></UCard>
<UCard><template #header><h2 class="font-semibold">Live output</h2></template><AnsiOutput :output="run?.output || ''"/></UCard>
</template>
<UCard v-else-if="view==='history'"><template #header>Execution history</template><div v-for="r in history" :key="r.id" class="py-2 border-b border-default"><UButton variant="ghost" @click="restore(r)">{{r.target}} · {{r.status}} · {{r.id.slice(0,8)}}</UButton></div></UCard>
<UCard v-else><template #header>Project explorer · {{filePath}}</template><UButton v-if="filePath!=='.'" variant="ghost" @click="browse(filePath.includes('/')?filePath.split('/').slice(0,-1).join('/')||'.':'.')">Parent</UButton><div v-for="f in files" :key="f.path"><UButton variant="ghost" :icon="f.directory?'i-lucide-folder':'i-lucide-file'" @click="f.directory?browse(f.path):openFile(f.path)">{{f.name}}</UButton></div><div v-if="openPath" class="mt-4 space-y-2"><UTextarea v-model="fileContent" :rows="20" class="w-full font-mono"/><UButton @click="saveFile">Save</UButton></div></UCard>
</main></div></div></UApp>
</template>
