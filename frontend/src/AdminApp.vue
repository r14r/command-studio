<script setup lang="ts">
import {ref,computed,onMounted,onBeforeUnmount} from 'vue'
import type {TreeItem} from '@nuxt/ui'
import ModelPrompt from './components/ModelPrompt.vue'
import AdminWorkflow from './components/AdminWorkflow.vue'
const promptModel=ref<any>(null)
const page=ref('configuration'),project=ref<any>(null),settings=ref<any>(null),info=ref<any>({}),models=ref<any[]>([]),download=ref<any>({}),message=ref(''),testing=ref(false),testOpen=ref(false),events=ref<any[]>([])
const headers={'Content-Type':'application/json','X-Studio-Request':'1'}
async function api(path:string,body?:any){const r=await fetch(path,body===undefined?{}:{method:'POST',headers,body:JSON.stringify(body)});const j=await r.json();if(!r.ok)throw Error(j.error||r.statusText);return j}
async function reload(){try{project.value=await api('/api/editor')}catch(e){message.value=String(e)}}
async function loadAI(){try{info.value=await api('/api/settings');settings.value=info.value.settings;models.value=await api('/api/models')}catch(e){message.value=String(e)}}
async function save(){try{await api('/api/settings',settings.value);message.value='Configuration saved'}catch(e){message.value=String(e)}}
async function poll(){try{const old=download.value.status;download.value=await api('/api/download');if(old!==download.value.status)models.value=await api('/api/models')}catch(e){message.value=String(e)}}
async function action(path:string,body:any){try{await api(path,body);await poll()}catch(e){message.value=String(e)}}
const workflowBusy=ref(false)
const workflowID=computed(()=>page.value.startsWith('wf:')?page.value.split(':')[1]:'')
const stepID=computed(()=>page.value.startsWith('wf:')?page.value.split(':').slice(2).join(':'):'')
function navigate(id:string){
 if(workflowBusy.value&&(!id.startsWith('wf:')||id.split(':')[1]!==workflowID.value))return
 page.value=id;message.value=''
}
type Nav=TreeItem&{id:string;children?:Nav[]}
function item(id:string,label:string,icon:string):Nav{return {id,label,icon,onSelect:(e:Event)=>{e.preventDefault();navigate(id)}}}
const tree=computed<Nav[]>(()=>[{id:'ai',label:'AI',defaultExpanded:true,children:[item('configuration','Configuration','i-lucide-settings'),item('models','Models','i-lucide-brain')]},{id:'workflow',label:'Workflows',defaultExpanded:true,children:[item('overview','Overview','i-lucide-list'),...Object.entries(project.value?.workflows||{}).sort(([a],[b])=>a.localeCompare(b)).map(([id,w]:[string,any])=>({...item('wf:'+id,w.workflow.label||id,'i-lucide-workflow'),defaultExpanded:false,children:[item('wf:'+id+':','Overview','i-lucide-list'),...(w.steps||[]).map((s:any,i:number)=>item('wf:'+id+':'+s.id,(i+1)+'. '+(s.label||s.id),'i-lucide-list-check'))]}))]}])
function key(i:TreeItem){return (i as Nav).id}
function find(items:Nav[],id:string):Nav|undefined{for(const n of items){if(n.id===id)return n;const child=find(n.children||[],id);if(child)return child}}
const selected=computed(()=>find(tree.value,workflowID.value&&!stepID.value?'wf:'+workflowID.value+':':page.value))
let timer:ReturnType<typeof setInterval>
let controller:AbortController|undefined
async function test(){if(testing.value)return;testOpen.value=true;testing.value=true;events.value=[];controller=new AbortController()
 try{const r=await fetch('/api/test/stream',{method:'POST',headers,body:'{}',signal:controller.signal});if(!r.ok||!r.body)throw Error(await r.text());const reader=r.body.getReader(),decoder=new TextDecoder();let pending='';while(true){const {value,done}=await reader.read();if(done)break;pending+=decoder.decode(value,{stream:true});const lines=pending.split('\n');pending=lines.pop()||'';for(const line of lines){if(!line)continue;const e=JSON.parse(line);const i=events.value.findIndex(x=>x.step===e.step);if(i<0)events.value.push(e);else events.value[i]=e}}if(!events.value.some(e=>e.step==='Overall'))throw Error('Test ended without final result')}catch(e){events.value.push({step:'Test',status:'failed',detail:String(e)})}finally{testing.value=false;controller=undefined}}
async function saved(id:string){await reload();page.value=id?'wf:'+id+':':'overview'}
onMounted(()=>{void loadAI();void reload();timer=setInterval(poll,1500)})
onBeforeUnmount(()=>{clearInterval(timer);controller?.abort()})
</script>
<template>
<UApp><div class="min-h-screen bg-default"><header class="border-b border-default flex justify-between items-center p-4"><h1 class="text-xl font-semibold">Command Studio – Administration</h1><UColorModeButton/></header>
<div class="grid md:grid-cols-[260px_minmax(0,1fr)]"><aside class="p-3 border-r border-default"><UTree :items="tree" :get-key="key" :model-value="selected" size="sm" aria-label="Administration navigation"/></aside>
<main class="p-4 min-w-0 space-y-3"><UAlert v-if="message" :title="message"/>
<UCard v-if="page==='configuration'&&settings"><template #header><h2 class="font-semibold">AI Configuration</h2></template><table class="w-full text-sm table-fixed"><thead><tr class="border-b border-default text-left"><th class="w-1/3 p-2">Name</th><th class="p-2">Value</th></tr></thead><tbody class="divide-y divide-default"><tr v-for="row in [['Data directory',info.directory],['Shared model directory',info.model_directory],['Embedded inference',info.embedded_available?'Available':'Not compiled']]" :key="row[0]"><th scope="row" class="p-2 text-left font-medium">{{row[0]}}</th><td class="p-2 break-all">{{row[1]}}</td></tr><tr><th scope="row" class="p-2 text-left">Enabled</th><td class="p-2"><UCheckbox v-model="settings.enabled" aria-label="Enabled"/></td></tr><tr><th scope="row" class="p-2 text-left">Provider</th><td class="p-2"><USelect v-model="settings.provider" :items="['embedded','llamacpp','ollama','openai-compatible','rules']" class="w-full" aria-label="Provider"/></td></tr><tr v-for="k in ['model',...(settings.provider==='llamacpp'?['runtime']:[]),...(['ollama','openai-compatible'].includes(settings.provider)?['endpoint']:[]),'threads','context_size','max_tokens','timeout_seconds']" :key="k"><th scope="row" class="p-2 text-left">{{({model:'Model',runtime:'Runtime executable',endpoint:'Endpoint',threads:'CPU threads',context_size:'Context size',max_tokens:'Max output tokens',timeout_seconds:'Timeout (seconds)'} as Record<string,string>)[k]||k}}</th><td class="p-2"><UInput v-if="['threads','context_size','max_tokens','timeout_seconds'].includes(k)" v-model.number="settings[k]" type="number" class="w-full" :aria-label="k"/><UInput v-else v-model="settings[k]" class="w-full" :aria-label="k"/></td></tr></tbody></table><div class="flex gap-2 mt-4"><UButton @click="save">Save configuration</UButton><UButton variant="outline" @click="test">Test saved configuration</UButton></div></UCard>
<UCard v-else-if="page==='models'"><template #header>Models</template><div v-for="m in models" :key="m.id" class="flex items-center gap-2 border-b border-default py-3"><div class="flex-1">{{m.id}}<p class="text-xs text-muted">{{m.file}} · {{m.installed?'Installed':'Not installed'}}</p><a :href="'https://huggingface.co/'+m.repository" target="_blank" rel="noopener" class="text-xs underline">Model card</a></div><UButton variant="outline" :disabled="!settings" @click="settings.model=m.file;page='configuration'">Select</UButton><UButton variant="outline" :disabled="!m.installed" @click="promptModel=m">Prompt</UButton><UButton :disabled="download.status==='downloading'" @click="action('/api/download',{id:m.id})">Download</UButton></div><UProgress :model-value="download.total?100*download.bytes/download.total:0"/><p>{{download.status}} {{download.error}}</p><UButton :disabled="download.status!=='downloading'" @click="action('/api/cancel',{})">Cancel download</UButton></UCard>
<UCard v-else-if="page==='overview'"><template #header><div class="flex justify-between"><h2>Workflow Overview</h2><UButton icon="i-lucide-plus" @click="page='new'">Create workflow</UButton></div></template><p class="text-xs text-muted mb-3">{{project?.path}}</p><UButton variant="ghost" @click="reload">Reload project</UButton><div v-for="(w,id) in project?.workflows" :key="id" class="flex items-center justify-between border-b border-default p-3"><div>{{w.workflow.label||id}}<p class="text-xs text-muted">{{w.steps.length}} steps · {{w.workflow.parallel?'Parallel':'Sequential'}}</p></div><UButton variant="outline" @click="page='wf:'+id">Open</UButton></div></UCard>
<AdminWorkflow v-else-if="project&&(page==='new'||page.startsWith('wf:'))" :key="page==='new'?'new':workflowID" :project="project" :id="workflowID" :step-id="stepID" @activity="workflowBusy=$event" @saved="saved"/>
</main></div></div>
<UModal v-model:open="testOpen" title="Configuration test" :dismissible="!testing"><template #body><div v-for="e in events" :key="e.step" class="border-b border-default py-2"><div class="flex justify-between"><strong>{{e.step}}</strong><span>{{e.status}} · {{e.duration?.toFixed(2)}}s</span></div><pre class="whitespace-pre-wrap break-all text-xs">{{e.detail}}</pre></div></template><template #footer><UButton v-if="testing" @click="controller?.abort()">Cancel test</UButton><UButton v-else @click="testOpen=false">Close</UButton></template></UModal>
<ModelPrompt v-if="promptModel" :model="promptModel" @close="promptModel=null"/>
</UApp></template>
