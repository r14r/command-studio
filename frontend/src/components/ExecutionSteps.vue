<script setup lang="ts">
import type {Target,Run} from '../types'
defineProps<{selected:Target|null;run:Run|null}>()
</script>
<template>
<UCard v-if="selected?.steps||run"><template #header><h2 class="font-semibold">Execution steps · {{run?.status||'pending'}}</h2></template><div v-for="step in (run?.steps||selected?.steps||[])" :key="step.id" class="flex gap-3 items-center py-2 border-b border-default"><UIcon :name="'status' in step&&step.status==='success'?'i-lucide-check-circle':'i-lucide-circle'"/><span>{{step.id}}</span><span class="ml-auto text-sm text-muted">{{'status' in step?step.status:'pending'}}</span><div v-if="'progress' in step&&step.progress" class="text-sm">{{step.progress.current}} / {{step.progress.total}} {{step.progress.message}}</div></div></UCard>

</template>
