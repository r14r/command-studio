// Record the web UI while running the showcase demos and write animated GIFs.
// Usage: node docs/scripts/demos.mjs [name ...]   (needs dist/command-studio and ffmpeg)
import { launchBrowser } from './browser.mjs'
import { spawn, execFileSync } from 'node:child_process'
import { mkdtemp, cp, mkdir, rm, writeFile } from 'node:fs/promises'
import { tmpdir } from 'node:os'
import { resolve } from 'node:path'
const repo=resolve(import.meta.dirname,'../..')
const out=resolve(repo,'docs/assets/demos')
const pick=async(page,index,value)=>{
 await page.locator('main').getByRole('combobox').nth(index).click()
 await page.waitForTimeout(700)
 await page.getByRole('option',{name:value,exact:true}).click()
 await page.waitForTimeout(700)
}
const demos={
 build:{label:'Build demo'},
 fail:{label:'Failure demo',status:'failed'},
 configure:{label:'Dependent dropdowns and checkbox',prepare:async p=>{await pick(p,0,'remote');await pick(p,1,'remote-fast')}},
 'source-pipeline':{label:'File input pipeline',prepare:async(p,root)=>{await p.locator('input[type=file]').setInputFiles(resolve(root,'notes.txt'));await p.waitForTimeout(1000)}},
 'complete-book':{label:'Build complete book (demo)',prepare:p=>pick(p,2,'sdxl')},
 'sequential-book':{label:'Sequential book pipeline'},
 'parallel-book':{label:'Parallel PDF and EPUB pipeline'},
 sequential:{label:'Sequential mixed commands'},
 parallel:{label:'Parallel rendering and join'},
 'complete-production':{label:'Complete production pipeline'}
}
const names=process.argv.length>2?process.argv.slice(2):Object.keys(demos)
for(const name of names)if(!demos[name])throw Error('Unknown demo: '+name)
await mkdir(out,{recursive:true})
const temp=await mkdtemp(resolve(tmpdir(),'studio-demos-'))
const browser=await launchBrowser()
const children=[]
async function record(name,port){
 const {label,prepare,status='success'}=demos[name]
 const root=resolve(temp,name),frames=resolve(temp,name+'-frames')
 await mkdir(root);await mkdir(frames)
 for(const file of ['studio.yaml','justfile','tools.just','demo.py','formats.json'])await cp(resolve(repo,'examples',file),resolve(root,file))
 await writeFile(resolve(root,'notes.txt'),'Chapter 1: The first snow\n')
 const url='http://127.0.0.1:'+port
 const child=spawn(resolve(repo,'dist/command-studio'),['serve','--no-browser','--root',root,'--port',String(port)],{stdio:'ignore'})
 children.push(child)
 for(let i=0;;i++){
  if(child.exitCode!==null||i>80)throw Error(name+': server not ready')
  try{if((await fetch(url+'/api/commands')).ok)break}catch{}
  await new Promise(r=>setTimeout(r,250))
 }
 const page=await browser.newPage({viewport:{width:1280,height:800},colorScheme:'light'})
 page.setDefaultTimeout(15000)
 await page.goto(url)
 const search=page.locator('#command-sidebar').getByPlaceholder('Search commands')
 await search.fill(label)
 const target=page.locator('#command-sidebar').getByRole('treeitem',{name:label,exact:true})
 for(let i=0;i<8&&!await target.isVisible();i++){
  const collapsed=page.locator('#command-sidebar [role="treeitem"][aria-expanded="false"]').first()
  if(await collapsed.isVisible())await collapsed.click();else await page.waitForTimeout(250)
 }
 await target.click()
 await page.getByRole('heading',{name:label,exact:true}).waitFor()
 // Capture frames with their real timestamps while the demo is driven below.
 const shots=[];let active=true
 const capture=(async()=>{while(active){
  const file=resolve(frames,String(shots.length).padStart(4,'0')+'.png'),time=Date.now()
  await page.screenshot({path:file});shots.push({file,time})
  await new Promise(r=>setTimeout(r,Math.max(0,200-(Date.now()-time))))
 }})()
 try{
  await page.waitForTimeout(1000)
  if(prepare)await prepare(page,root)
  await page.getByRole('button',{name:'Run',exact:true}).click()
  await page.getByTestId('execution-status').filter({hasText:new RegExp('^'+status+'$')}).waitFor({timeout:40000})
  await page.waitForTimeout(800)
 }catch(error){await page.screenshot({path:resolve(repo,'dist/demo-failure-'+name+'.png')});throw error}
 finally{active=false;await capture.catch(()=>{})}
 const list=shots.map((s,i)=>`file '${s.file}'\nduration ${i+1<shots.length?(shots[i+1].time-s.time)/1000:3}`).join('\n')+`\nfile '${shots.at(-1).file}'\n`
 await writeFile(resolve(frames,'list.txt'),list)
 execFileSync('ffmpeg',['-v','error','-y','-f','concat','-safe','0','-i',resolve(frames,'list.txt'),'-vf','fps=5,split[a][b];[a]palettegen=max_colors=128[p];[b][p]paletteuse=dither=none:diff_mode=rectangle',resolve(out,name+'.gif')])
 await page.close();child.kill()
 console.log('[OK]',name,shots.length+' frames')
}
try{
 const queue=names.map((name,i)=>[name,18100+i])
 await Promise.all([1,2,3].map(async()=>{for(let next;next=queue.shift();)await record(...next)}))
}finally{await browser.close();for(const child of children)child.kill();await rm(temp,{recursive:true,force:true})}
