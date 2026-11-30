import { launchBrowser } from './browser.mjs'
import { spawn } from 'node:child_process'
import { mkdtemp, cp, mkdir, rm } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { resolve } from 'node:path'
const repo=resolve(import.meta.dirname,'../..')
const out=resolve(repo,'docs/assets/screenshots')
await mkdir(out,{recursive:true})
const temp=await mkdtemp(resolve(tmpdir(),'studio-docs-'))
const browser=await launchBrowser()
const page=await browser.newPage({viewport:{width:1440,height:1000},colorScheme:'light'})
const children=[]
const shot=async name=>page.screenshot({path:resolve(out,name+'.png'),fullPage:true})
async function open(example,port){
 const root=resolve(temp,example)
 await mkdir(root,{recursive:true})
 for(const name of ['studio.yaml','justfile','tools.just','demo.py','formats.json']) await cp(resolve(repo,'examples',name),resolve(root,name))
 const child=spawn(resolve(repo,'dist/command-studio'),['serve','--no-browser','--root',root,'--port',String(port)],{stdio:'inherit'})
 children.push(child)
 let ready=false
 for(let i=0;i<80;i++){if(child.exitCode!==null)throw Error('server exited');try{if((await fetch('http://127.0.0.1:'+port+'/api/commands')).ok){ready=true;break}}catch{}await new Promise(r=>setTimeout(r,250))}
 if(!ready)throw Error('server not ready')
 await page.goto('http://127.0.0.1:'+port)
}
try{
 await open('basic',18081)
 await page.getByRole('treeitem',{name:/test/i}).first().click()
 await page.getByRole('combobox').first().waitFor()
 await shot('just-command')
 await open('universal',18082)
 await page.getByRole('treeitem',{name:'Generate images',exact:true}).last().click()
 await page.getByRole('combobox').first().waitFor()
 await shot('command')
 await page.getByRole('treeitem',{name:'Build complete book (demo)',exact:true}).click()
 await page.getByRole('combobox').nth(2).click()
 await page.getByRole('option',{name:'sdxl',exact:true}).waitFor()
 await shot('dependent-dropdown')
 await page.getByRole('option',{name:'sdxl',exact:true}).click()
 await shot('workflow')
 await page.getByRole('button',{name:'Run',exact:true}).click()
 await page.getByTestId('execution-status').filter({hasText:/^success$/}).waitFor({timeout:30000})
 await shot('completed')
 await page.getByRole('button',{name:'History',exact:true}).click()
 await page.getByText(/complete-book · success/).waitFor()
 await shot('history')
 await page.getByRole('button',{name:'Explorer',exact:true}).click()
 await page.getByRole('button',{name:'studio.yaml',exact:true}).click()
 await page.locator('textarea').waitFor()
 await shot('explorer')
}finally{await browser.close();for(const child of children)child.kill();await rm(temp,{recursive:true,force:true})}
