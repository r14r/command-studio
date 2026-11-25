export default defineNuxtConfig({ssr: false, modules: ['@nuxt/ui'], css: ['~/assets/css/main.css'], devtools: { enabled: false }, nitro: { prerender: { routes: ['/'] } }})
