<script setup lang="ts">
import { ref } from 'vue'
import type { Param } from '../types'
const props=defineProps<{params:Param[];busy:boolean;loading:boolean;stacked?:boolean}>()
const values=defineModel<Record<string,string>>('values',{required:true})
const emit=defineEmits<{refresh:[];uploading:[active:boolean]}>()
const uploading=ref(''),error=ref('')
function update(name:string,value:unknown,refresh=false){values.value={...values.value,[name]:String(value??'')};if(refresh)emit('refresh')}
function choices(p:Param){return p.choices??(p.options||[]).map(value=>({label:value,value}))}
async function upload(p:Param,file?:File){
 if(!file||props.busy||props.loading||uploading.value)return
 if(file.size>32*1024*1024){error.value='File exceeds 32 MiB';return}
 uploading.value=p.name;error.value='';emit('uploading',true)
 try{
  const body=new FormData();body.append('file',file)
  const r=await fetch('/api/upload',{method:'POST',headers:{'X-Studio-Request':'1'},body})
  const result=await r.json();if(!r.ok)throw Error(result.error||r.statusText)
  update(p.name,result.path,true)
 }catch(e){error.value=String(e)}finally{uploading.value='';emit('uploading',false)}
}
function chooseFile(p:Param,event:Event){const el=event.target as HTMLInputElement;void upload(p,el.files?.[0]);el.value=''}
</script>
<template>
 <div :class="stacked?'grid gap-3':'flex flex-wrap gap-x-4 gap-y-3 items-start'">
  <template v-for="p in params" :key="p.name">
   <div :class="stacked?'min-w-0':'min-w-0 w-48 max-w-full'">
    <UCheckbox v-if="p.type==='checkbox'" :model-value="values[p.name]==='true'" :label="p.label||p.name" :description="p.description||undefined" :disabled="busy||loading||!!uploading" size="sm" @update:model-value="v=>update(p.name,v===true,true)"/>
    <UFormField v-else :label="p.label||p.name" :description="p.description||undefined" :required="p.required" size="sm">
     <USelect v-if="p.type==='select'||p.provider||p.options?.length" :model-value="values[p.name]" :items="choices(p)" class="w-full" size="sm" :disabled="busy||loading||!!uploading" @update:model-value="v=>update(p.name,v,true)"/>
     <template v-else>
      <UInput :model-value="values[p.name]" :type="p.type==='password'?'password':p.type==='number'?'number':'text'" size="sm" class="w-full" :disabled="busy||!!uploading" @update:model-value="v=>update(p.name,v)" @change="emit('refresh')"/>
      <label v-if="p.type==='file'" class="mt-1 flex items-center justify-center gap-1 rounded border border-dashed border-default p-2 text-xs text-muted cursor-pointer" @dragover.prevent @drop.prevent="upload(p,$event.dataTransfer?.files[0])">
       <UIcon name="i-lucide-upload" class="size-4"/>
       {{ uploading===p.name?'Uploading…':'Choose or drop file' }}
       <input type="file" class="sr-only" :disabled="busy||loading||!!uploading" @change="chooseFile(p,$event)"/>
      </label>
     </template>
    </UFormField>
   </div>
  </template>
  <p v-if="error" class="text-xs text-error" role="alert">{{error}}</p>
 </div>
</template>
