import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
export default defineConfig({
 plugins:[vue(),ui({icon:{clientBundle:{scan:true}}})],
 server:{host:'127.0.0.1',proxy:{'/api':{target:'http://127.0.0.1:8080',changeOrigin:true,configure(proxy){proxy.on('proxyReq',req=>{req.removeHeader('origin')})}}}},
 build:{outDir:'dist',emptyOutDir:true}
})
