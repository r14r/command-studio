<script setup lang="ts">
import type {Run} from '../types'
defineProps<{history:Run[]}>()
const emit=defineEmits<{restore:[run:Run]}>()
</script>
<template>
<UCard><template #header>Execution history</template><div v-for="r in history" :key="r.id" class="py-2 border-b border-default"><UButton variant="ghost" @click="emit('restore',r)">{{r.target}} · {{r.status}} · {{r.id.slice(0,8)}}</UButton></div></UCard>

</template>
