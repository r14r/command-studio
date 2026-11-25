<script setup lang="ts">
import type {Target,Param,Run} from '../types'
defineProps<{selected:Target|null;params:Param[];busy:boolean;loading:boolean;run:Run|null}>()
const values=defineModel<Record<string,string>>('values',{required:true})
const emit=defineEmits<{execute:[resume:boolean];cancel:[];refresh:[]}>()
</script>
<template>
<UCard v-if="selected"><template #header><h2 class="text-lg font-semibold">{{selected.label}}</h2><p class="text-sm text-muted">{{selected.description}}</p><p class="text-xs text-muted">{{selected.application||'Workflow'}} · {{selected.id}}</p></template>
<form class="space-y-4" @submit.prevent="emit('execute',false)"><UFormField v-for="p in params" :key="p.name" :label="p.label||p.name" :description="p.description" :required="p.required">
<USelect v-if="p.type==='select'||p.provider||p.options?.length" v-model="values[p.name]" :items="p.choices||p.options||[]" class="w-full" :disabled="busy||loading" @update:model-value="emit('refresh')"/>
<UCheckbox v-else-if="p.type==='checkbox'" :model-value="values[p.name]==='true'" @update:model-value="v=>{values[p.name]=String(v===true);emit('refresh')}" :disabled="busy"/>
<UInput v-else v-model="values[p.name]" :type="p.type==='password'?'password':'text'" class="w-full" :disabled="busy" @change="emit('refresh')"/>
</UFormField><div class="flex items-center gap-3"><UButton type="submit" icon="i-lucide-play" :disabled="busy||loading">Run</UButton><UIcon v-if="busy" name="i-lucide-loader-circle" class="animate-spin size-5"/><UButton v-if="busy&&run" color="error" variant="outline" @click="emit('cancel')">Cancel</UButton><UButton v-if="run?.workflow&&['failed','cancelled','interrupted'].includes(run.status)" variant="outline" @click="emit('execute',true)">Resume</UButton></div></form></UCard>
<UCard v-else><p class="text-muted">Select a command or workflow.</p></UCard>

</template>
