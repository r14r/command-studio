import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import ui from '@nuxt/ui/vue-plugin'
import App from './App.vue'
import AdminApp from './AdminApp.vue'
import './assets/main.css'
const router=createRouter({history:createWebHistory(),routes:[{path:'/',component:{render:()=>null}}]})
async function boot(){let admin=false;try{const r=await fetch('/api/admin-mode');if(r.ok)admin=(await r.json()).admin===true}catch{}createApp(admin?AdminApp:App).use(router).use(ui).mount('#app')}
void boot()
