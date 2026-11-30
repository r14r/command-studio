import { launchBrowser } from './browser.mjs'
import { spawn } from 'node:child_process'
import { mkdtemp, cp, mkdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { resolve } from 'node:path'
const repo=resolve(import.meta.dirname,'../..')
const out=resolve(repo,'docs/assets/screenshots')
await mkdir(out,{recursive:true})
const temp=await mkdtemp(resolve(tmpdir(),'studio-docs-'))
const browser=await launchBrowser()
const page=await browser.newPage({viewport:{width:1440,height:1000},colorScheme:'light'})
const children=[]
const diagnostics=[]
page.on('pageerror',error=>diagnostics.push('PAGE ERROR: '+error.stack))
page.on('console',message=>{if(message.type()==='error'||message.type()==='warning')diagnostics.push('CONSOLE '+message.type()+': '+message.text())})
page.on('requestfailed',request=>diagnostics.push('REQUEST FAILED: '+request.url()+' '+request.failure()?.errorText))
page.on('response',response=>{if(response.status()>=400&&!response.url().endsWith('/api/admin-mode'))diagnostics.push('HTTP '+response.status()+': '+response.url())})
async function chooseTarget(label){
 const sidebar=page.locator('#command-sidebar')
 await sidebar.getByPlaceholder('Search commands').waitFor({timeout:15000})
 await sidebar.getByPlaceholder('Search commands').fill(label)
 const target=sidebar.getByRole('treeitem',{name:label,exact:true})
 // Filtering leaves only relevant groups. Expand collapsed ancestors if needed.
 for(let i=0;i<8;i++){
  if(await target.isVisible())break
  const collapsed=sidebar.locator('[role="treeitem"][aria-expanded="false"]').first()
  if(await collapsed.isVisible())await collapsed.click()
  else break
 }
 await target.click()
 await page.getByRole('heading',{name:label,exact:true}).waitFor()
 await sidebar.getByPlaceholder('Search commands').fill('')
}
async function profileNavigate(label){
 await page.getByRole('button',{name:'Profile menu'}).click()
 await page.getByRole('button',{name:label,exact:true}).click()
}

const shot=async name=>page.screenshot({path:resolve(out,name+'.png'),fullPage:true})
async function open(example,port){
 const root=resolve(temp,example)
 await mkdir(root,{recursive:true})
 for(const name of ['studio.yaml','justfile','tools.just','demo.py','formats.json']) await cp(resolve(repo,'examples',name),resolve(root,name))
 const child=spawn(resolve(repo,'dist/command-studio'),['serve','--no-browser','--root',root,'--port',String(port)],{stdio:'inherit'})
 children.push(child)
 let ready=false;let catalog
 for(let i=0;i<80;i++){if(child.exitCode!==null)throw Error('server exited');try{const response=await fetch('http://127.0.0.1:'+port+'/api/commands');if(response.ok){catalog=await response.json();if(Array.isArray(catalog)&&catalog.length){ready=true;break}}}catch{}await new Promise(r=>setTimeout(r,250))}
 if(!ready)throw Error('server not ready')
 console.log('Catalog:',catalog.map(c=>c.label).join(', '))
 await page.goto('http://127.0.0.1:'+port)
 await page.getByPlaceholder('Search commands').waitFor({timeout:15000})
 await page.getByRole('treeitem').first().waitFor({timeout:15000})
}
try{
 await open('basic',18081)
 await chooseTarget('Run tests')
 await page.getByRole('combobox').first().waitFor()
 await shot('just-command')
 await open('universal',18082)
 await chooseTarget('Generate images')
 await page.getByRole('combobox').first().waitFor()
 await shot('command')
 await chooseTarget('Build complete book (demo)')
 await page.getByRole('combobox').nth(2).click()
 await page.getByRole('option',{name:'sdxl',exact:true}).waitFor()
 await shot('dependent-dropdown')
 await page.getByRole('option',{name:'sdxl',exact:true}).click()
 await shot('workflow')
 await page.getByRole('button',{name:'Run',exact:true}).click()
 await page.getByTestId('execution-status').filter({hasText:/^success$/}).waitFor({timeout:30000})
 await shot('completed')
 await profileNavigate('History')
 await page.getByText(/complete-book · success/).waitFor()
 await shot('history')
 await profileNavigate('Explorer')
 await page.getByRole('button',{name:'studio.yaml',exact:true}).click()
 await page.locator('textarea').waitFor()
 await shot('explorer')
}catch(error){
 const debug=resolve(repo,'dist/docs-screenshot-debug')
 await mkdir(debug,{recursive:true})
 try{await page.screenshot({path:resolve(debug,'failure.png'),fullPage:true})}catch{}
 try{await writeFile(resolve(debug,'page.html'),await page.content())}catch{}
 try{await writeFile(resolve(debug,'page.txt'),await page.locator('body').innerText({timeout:3000}))}catch{}
 await writeFile(resolve(debug,'browser.log'),[String(error),...diagnostics].join('\n'))
 console.error('Screenshot diagnostics:',debug)
 console.error(diagnostics.join('\n'))
 throw error
}finally{await browser.close();for(const child of children)child.kill();await rm(temp,{recursive:true,force:true})}
