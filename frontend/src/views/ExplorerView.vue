<script setup lang="ts">
defineProps<{filePath:string;files:{name:string;directory:boolean;path:string}[];openPath:string}>()
const fileContent=defineModel<string>('content',{required:true})
const emit=defineEmits<{browse:[path:string];open:[path:string];save:[]}>()
</script>
<template>
<UCard><template #header>Project explorer · {{filePath}}</template><UButton v-if="filePath!=='.'" variant="ghost" @click="emit('browse',filePath.includes('/')?filePath.split('/').slice(0,-1).join('/')||'.':'.')">Parent</UButton><div v-for="f in files" :key="f.path"><UButton variant="ghost" :icon="f.directory?'i-lucide-folder':'i-lucide-file'" @click="f.directory?emit('browse',f.path):emit('open',f.path)">{{f.name}}</UButton></div><div v-if="openPath" class="mt-4 space-y-2"><UTextarea v-model="fileContent" :rows="20" class="w-full font-mono"/><UButton @click="emit('save')">Save</UButton></div></UCard>

</template>
