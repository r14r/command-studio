<script setup lang="ts">
const layout=defineModel<'header'|'column'|'start'>('layout',{required:true})
const display=defineModel<'compact'|'details'>('display',{required:true})
defineProps<{uploading:boolean}>()
const emit=defineEmits<{navigate:[view:string]}>()
const open=defineModel<boolean>('open',{default:false})
function navigate(view:string){open.value=false;emit('navigate',view)}
</script>
<template>
 <UPopover v-model:open="open" :content="{align:'end',side:'bottom',sideOffset:8}">
  <UButton icon="i-lucide-user-circle" trailing-icon="i-lucide-chevron-down" variant="ghost" color="neutral" aria-label="Profile menu">Profile</UButton>
  <template #content>
   <div class="w-64 p-2 space-y-1">
    <UButton v-for="item in [{id:'commands',label:'Commands',icon:'i-lucide-terminal'},{id:'history',label:'History',icon:'i-lucide-history'},{id:'files',label:'Explorer',icon:'i-lucide-folder-open'},{id:'admin',label:'Admin',icon:'i-lucide-settings'}]" :key="item.id" :icon="item.icon" variant="ghost" color="neutral" block class="justify-start" @click="navigate(item.id)">{{item.label}}</UButton>
    <div class="border-t border-default my-2"/>
    <div class="flex items-center justify-between gap-2 p-1 text-sm">Theme<UColorModeSelect size="sm" class="w-32"/></div>
    <label class="flex items-center justify-between gap-2 p-1 text-sm">Layout<select :disabled="uploading" v-model="layout" class="rounded border border-default bg-default px-2 py-1"><option value="header">Header</option><option value="column">Column</option><option value="start">Start</option></select></label>
    <label class="flex items-center justify-between gap-2 p-1 text-sm">Display<select v-model="display" class="rounded border border-default bg-default px-2 py-1"><option value="details">Details</option><option value="compact">Kompakt</option></select></label>
   </div>
  </template>
 </UPopover>
</template>
