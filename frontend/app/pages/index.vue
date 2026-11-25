<script setup lang="ts">
type Param={name:string;label:string;description:string;type:string;default:string;required:boolean;options:string[]|null}
type Command={id:string;application:string;label:string;description:string;group:string;confirm:boolean;parameters:Param[]|null}
const {data:commands,error}=await useFetch<Command[]>('/api/commands',{server:false,default:()=>[]})
const selected=ref<Command|null>(null), values=ref<Record<string,string>>({}), output=ref(''), busy=ref(false), loading=ref(false), message=ref(''), query=ref('')
let request=0
const groups=computed(()=>Object.entries((commands.value||[]).filter(c=>(c.label+' '+c.id).toLowerCase().includes(query.value.toLowerCase())).reduce<Record<string,Command[]>>((a,c)=>{(a[c.group]??=[]).push(c);return a},{})))
async function choose(c:Command){if(busy.value)return;const id=++request;loading.value=true;message.value='';try{const item=await $fetch<Command>('/api/command',{query:{id:c.id},headers:{'X-Wizard-Request':'1'}});if(id!==request)return;selected.value=item;values.value=Object.fromEntries((item.parameters||[]).map(p=>[p.name,p.default||'']))}catch(e){if(id===request)message.value=String(e)}finally{if(id===request)loading.value=false}}
async function run(){if(!selected.value||busy.value||loading.value)return;const c=selected.value;if(!window.confirm('Run '+c.label+'?'))return;busy.value=true;message.value='';output.value='';try{const result=await $fetch<{ok:boolean;output:string;error?:string}>('/api/run',{method:'POST',headers:{'X-Wizard-Request':'1','Content-Type':'application/json'},body:{id:c.id,values:values.value,confirmed:true}});output.value=result.output;message.value=result.ok?'OK — Completed':result.error||'Failed'}catch(e){message.value=String(e)}finally{busy.value=false}}
</script>
<template>
<div class="min-h-screen flex flex-col bg-default">
<header class="flex items-center justify-between border-b border-default px-6 py-4"><h1 class="text-xl font-semibold">Just Wizard</h1><UColorModeButton /></header>
<div class="grid md:grid-cols-[280px_1fr] flex-1">
<aside class="border-r border-default p-4 space-y-4"><UInput v-model="query" placeholder="Search commands" icon="i-lucide-search" class="w-full"/><p v-if="error" class="text-error">Backend unavailable</p><section v-for="[group,items] in groups" :key="group"><h2 class="text-xs uppercase text-muted mb-2">{{group}}</h2><UButton v-for="item in items" :key="item.id" block :disabled="busy" :variant="selected?.id===item.id?'soft':'ghost'" color="neutral" class="justify-start mb-1" icon="i-lucide-terminal" @click="choose(item)">{{item.label}}</UButton></section></aside>
<main class="p-6 space-y-5"><UAlert v-if="message" :title="message" color="neutral"/><div v-if="loading" class="text-muted">Loading parameters…</div>
<UCard v-if="selected"><template #header><h2 class="text-lg font-semibold">{{selected.label}}</h2><p class="text-sm text-muted">{{selected.description}}</p><p class="text-xs text-muted mt-2">{{selected.application}} · {{selected.id}}</p></template>
<form class="space-y-4" @submit.prevent="run"><UFormField v-for="p in selected.parameters||[]" :key="p.name" :label="p.label||p.name" :description="p.description" :required="p.required">
<USelect v-if="p.options?.length" v-model="values[p.name]" :items="p.options" class="w-full" :disabled="busy"/>
<UCheckbox v-else-if="p.type==='checkbox'" :model-value="values[p.name]==='true'" @update:model-value="v=>values[p.name]=String(v===true)" :disabled="busy"/>
<UInput v-else v-model="values[p.name]" :type="p.type==='password'?'password':'text'" class="w-full" :disabled="busy"/>
</UFormField><div class="flex items-center gap-3"><UButton type="submit" icon="i-lucide-play" :disabled="busy||loading">Run</UButton><UIcon v-if="busy" name="i-lucide-loader-circle" class="animate-spin size-5"/></div></form></UCard>
<UCard v-else><p class="text-muted">Select a command from the sidebar.</p></UCard>
<UCard><template #header><div class="flex justify-between"><h2 class="font-semibold">Command output</h2><UButton variant="ghost" color="neutral" size="sm" @click="output=''">Clear</UButton></div></template><pre class="whitespace-pre-wrap break-all min-h-48 max-h-96 overflow-auto text-sm bg-slate-950 text-slate-100 p-4 rounded">{{output||'Ready'}}</pre></UCard></main>
</div></div>
</template>
