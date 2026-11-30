<script setup lang="ts">
import {ref,computed,onMounted,watch} from 'vue'
const props=defineProps<{mode:'providers'|'models'}>()
const emit=defineEmits<{activated:[];saved:[]}>()
const catalog=ref<any>({providers:[],models:[]}), error=ref(''), notice=ref(''), draft=ref<any>(null), choices=ref<string[]>([]), busy=ref(false)
const hfResults=ref<any[]>([]), hfQuery=ref('')
const kinds=[{label:'HuggingFace LLM',value:'embedded'},{label:'Ollama',value:'ollama'},{label:'OpenAI-compatible',value:'openai-compatible'},{label:'Rules',value:'rules'}]
const providerMode=computed(()=>props.mode==='providers')
const records=computed(()=>providerMode.value?catalog.value.providers:catalog.value.models)
const providers=computed(()=>catalog.value.providers.filter((p:any)=>p.kind!=='rules').map((p:any)=>({label:p.name,value:p.id})))
const defaults=computed(()=>[{label:'None',value:''},...catalog.value.models.filter((m:any)=>m.provider===draft.value?.id).map((m:any)=>({label:m.name,value:m.id}))])
async function api(path:string,body?:any){const r=await fetch(path,body===undefined?{}:{method:'POST',headers:{'Content-Type':'application/json','X-Studio-Request':'1'},body:JSON.stringify(body)});const j=await r.json();if(!r.ok)throw Error(j.error||r.statusText);return j}
async function load(){try{catalog.value=await api('/api/ai/catalog')}catch(e){error.value=String(e)}}
function edit(row?:any){error.value='';notice.value='';choices.value=[];hfResults.value=[];hfQuery.value='';draft.value=row?{...row}:providerMode.value?{id:crypto.randomUUID(),name:'',kind:'embedded',default_model:'',runtime:'',endpoint:'http://127.0.0.1:11434',threads:4,context_size:4096,max_tokens:2048,timeout_seconds:180}:{id:crypto.randomUUID(),name:'',provider:providers.value[0]?.value||'',model:''}}
async function persist(next:any){catalog.value=await api('/api/ai/catalog',next);emit('saved')}
async function save(){try{const next=JSON.parse(JSON.stringify(catalog.value));const list=next[props.mode];const i=list.findIndex((r:any)=>r.id===draft.value.id);if(i<0)list.push(draft.value);else list[i]=draft.value;await persist(next);draft.value=null;notice.value='Saved. Activate a provider or model to apply it to inference.'}catch(e){error.value=String(e)}}
async function remove(row:any){if(!window.confirm('Delete '+row.name+' from configuration? Model files will not be deleted.'))return;try{const next=JSON.parse(JSON.stringify(catalog.value));if(providerMode.value&&next.models.some((m:any)=>m.provider===row.id))throw Error('Remove or reassign this provider’s models first.');next[props.mode]=next[props.mode].filter((r:any)=>r.id!==row.id);if(!providerMode.value)for(const p of next.providers)if(p.default_model===row.id)p.default_model='';await persist(next)}catch(e){error.value=String(e)}}
const isHF=computed(()=>catalog.value.providers.find((p:any)=>p.id===draft.value?.provider)?.kind==='embedded')
async function searchHF(){busy.value=true;error.value='';try{hfResults.value=await api('/api/ai/huggingface/search',{query:hfQuery.value});notice.value=hfResults.value.length+' public GGUF files found; runtime compatibility must be tested.'}catch(e){error.value=String(e)}finally{busy.value=false}}
function chooseHF(value:string){const m=hfResults.value.find(x=>x.repository+'/'+x.file===value);if(m){draft.value.model=m.file;draft.value.repository=m.repository;if(!draft.value.name)draft.value.name=m.repository.split('/').pop()||m.repository}}
async function search(){busy.value=true;error.value='';try{const p=catalog.value.providers.find((p:any)=>p.id===draft.value.provider);if(!p)throw Error('Select a provider first');choices.value=await api('/api/ai/discover',p);notice.value=choices.value.length?choices.value.length+' models found':'No models found; enter a model identifier manually.'}catch(e){error.value=String(e)}finally{busy.value=false}}
async function activate(row:any){try{await api('/api/ai/activate',providerMode.value?{provider:row.id,model:''}:{provider:row.provider,model:row.id});notice.value='Active inference configuration updated';emit('activated')}catch(e){error.value=String(e)}}
function providerName(id:string){return catalog.value.providers.find((p:any)=>p.id===id)?.name||id}
watch(()=>props.mode,()=>{draft.value=null;error.value='';notice.value='';choices.value=[];void load()})
onMounted(load)
</script>
<template>
<UCard><template #header><div class="flex items-center justify-between"><h2 class="font-semibold">{{providerMode?'Providers':'Models'}}</h2><UButton icon="i-lucide-plus" @click="edit()">Add {{providerMode?'provider':'model'}}</UButton></div></template>
<div class="space-y-3">
<UAlert v-if="error" color="error" :title="error"/><UAlert v-if="notice" :title="notice"/>
<div v-for="r in records" :key="r.id" class="flex flex-wrap items-center gap-2 border-b border-default py-2"><div class="flex-1 min-w-36"><strong>{{r.name}}</strong><p class="text-xs text-muted">{{providerMode?(kinds.find(k=>k.value===r.kind)?.label||r.kind):providerName(r.provider)+' · '+r.model}}</p><p v-if="providerMode&&r.default_model" class="text-xs text-muted">Default: {{catalog.models.find((m:any)=>m.id===r.default_model)?.name}}</p></div>
<UButton variant="outline" @click="activate(r)">Activate</UButton><UButton variant="outline" @click="edit(r)">Edit</UButton><UButton color="error" variant="ghost" @click="remove(r)">Delete</UButton></div>
<div v-if="draft" class="space-y-3 border border-default rounded p-3"><h3 class="font-semibold">Edit {{providerMode?'provider':'model'}}</h3>
<UFormField label="Name"><UInput v-model="draft.name" class="w-full"/></UFormField>
<template v-if="providerMode"><UFormField label="Provider type"><USelect v-model="draft.kind" :items="kinds" class="w-full"/></UFormField>

<UFormField v-if="['ollama','openai-compatible'].includes(draft.kind)" label="Local endpoint"><UInput v-model="draft.endpoint" class="w-full"/></UFormField>
<UFormField v-if="draft.kind!=='rules'" label="Default model"><USelect v-model="draft.default_model" :items="defaults" class="w-full"/></UFormField>
<UFormField v-for="k in ['threads','context_size','max_tokens','timeout_seconds']" :key="k" :label="k"><UInput v-model.number="draft[k]" type="number" class="w-full"/></UFormField></template>
<template v-else><UFormField label="Provider"><USelect v-model="draft.provider" :items="providers" class="w-full" @update:model-value="choices=[];hfResults=[];draft.model='';draft.repository=''"/></UFormField>
<UFormField label="Model"><div class="flex gap-2"><UInput v-model="draft.model" class="flex-1" placeholder="Model identifier or GGUF filename"/><UButton icon="i-lucide-search" :loading="busy" @click="search">Local search</UButton></div></UFormField>
<template v-if="isHF"><UFormField label="Hugging Face search"><div class="flex gap-2"><UInput v-model="hfQuery" placeholder="e.g. Qwen2.5" class="flex-1"/><UButton :loading="busy" @click="searchHF">Search Hugging Face</UButton></div></UFormField><UFormField v-if="hfResults.length" label="Public GGUF models"><USelect :items="hfResults.map(m=>({label:m.repository+' / '+m.file,value:m.repository+'/'+m.file}))" class="w-full" @update:model-value="chooseHF($event)"/></UFormField><UFormField v-if="draft.repository" label="Repository"><UInput v-model="draft.repository" class="w-full"/></UFormField></template><UFormField v-if="choices.length" label="Discovered models"><USelect :model-value="draft.model" :items="choices" class="w-full" @update:model-value="draft.model=$event"/></UFormField></template>
<div class="flex gap-2"><UButton @click="save">Save</UButton><UButton variant="outline" @click="draft=null">Cancel</UButton></div></div></div></UCard>
</template>
