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
const treeItems = computed<NavigationItem[]>(()=>{
 const roots:NavigationItem[]=[]
 for(const [group,list] of groups.value){
  let level=roots;let path=''
  for(const name of group.split(' / ')){
   path+= '/'+name;const id='group:'+path
   let node=level.find(n=>n.id===id)
   if(!node){node={id,label:name,defaultExpanded:true,children:[],onSelect:(event:Event)=>event.preventDefault()};level.push(node)}
   level=node.children!
  }
  for(const item of list){level.push({id:targetKey(item),label:item.label,target:item,disabled:busy.value,onSelect:(event:Event)=>{event.preventDefault();if(!busy.value)choose(item)}})}
 }
 return roots
})
function find(items:NavigationItem[],id:string):NavigationItem|undefined{for(const item of items){if(item.id===id)return item;const child=find(item.children||[],id);if(child)return child}}
const selectedTreeItem=computed(()=>selected.value?find(treeItems.value,targetKey(selected.value)):undefined)

</script>
<template>
<aside class="border-r border-default p-4 space-y-4"><UInput v-model="query" placeholder="Search commands" icon="i-lucide-search" class="w-full"/><UTree :items="treeItems" :model-value="selectedTreeItem" :get-key="getTreeKey" color="primary" size="sm" aria-label="Commands and workflows" :ui="{linkLeadingIcon:'hidden'}"/><p v-if="!treeItems.length" class="text-sm text-muted">No matching commands.</p></aside>
</template>
