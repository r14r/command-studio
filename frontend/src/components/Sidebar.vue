<script setup lang="ts">
import { computed } from 'vue'
import type { TreeItem } from '@nuxt/ui'
import type { Target } from '../types'
const props=defineProps<{items:Target[];selected:Target|null;busy:boolean}>()
const emit=defineEmits<{choose:[target:Target]}>()
const items=computed(()=>props.items)
const selected=computed(()=>props.selected)
const busy=computed(()=>props.busy)
const query=defineModel<string>('query',{default:''})
function choose(item:Target){emit('choose',item)}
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

</script>
<template>
<aside class="border-r border-default p-4 space-y-4"><UInput v-model="query" placeholder="Search commands" icon="i-lucide-search" class="w-full"/><UTree :items="treeItems" :model-value="selectedTreeItem" :get-key="getTreeKey" color="primary" size="sm" aria-label="Commands and workflows" :ui="{linkLeadingIcon:'hidden'}"/><p v-if="!treeItems.length" class="text-sm text-muted">No matching commands.</p></aside>
</template>
