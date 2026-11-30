import { chromium } from 'playwright'
import { access } from 'node:fs/promises'
import { constants } from 'node:fs'
import { platform, release } from 'node:os'
import { execFileSync } from 'node:child_process'

export function browserCandidates(env=process.env, os=platform(), kernel=release()) {
 if (env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH) return [env.PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH]
 if (os==='darwin' && Number(kernel.split('.')[0])<=21) return [
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/Applications/Chromium.app/Contents/MacOS/Chromium',
  '/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge',
  '/Applications/Brave Browser.app/Contents/MacOS/Brave Browser',
  '/opt/local/bin/chromium',
  '/usr/local/bin/chromium'
 ]
 return []
}

export async function launchBrowser(){
 const candidates=browserCandidates()
 if(candidates.length){
  const failures=[]
  for(const executablePath of candidates){
   try{
    await access(executablePath,constants.X_OK)
    const browser=await chromium.launch({executablePath})
    console.log('Using browser:',executablePath)
    return browser
   }catch(e){failures.push(executablePath+': '+e.message)}
  }
  throw Error('No compatible local Chromium browser could be launched. Set PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH to an installed executable.\n'+failures.join('\n'))
 }
 try{return await chromium.launch()}catch(e){
  // Install only if the expected bundled executable is missing.
  try{await access(chromium.executablePath(),constants.X_OK);throw e}catch(check){if(check===e||check.code!=='ENOENT')throw check}
  execFileSync(process.execPath,[new URL('../node_modules/playwright/cli.js',import.meta.url).pathname,'install','chromium'],{stdio:'inherit'})
  return chromium.launch()
 }
}
