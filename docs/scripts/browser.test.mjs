import {test} from 'node:test'
import assert from 'node:assert/strict'
import {browserCandidates} from './browser.mjs'
test('explicit executable wins on every OS',()=>assert.deepEqual(browserCandidates({PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH:'/custom/chrome'},'linux','6.0'),['/custom/chrome']))
test('Monterey uses local Chromium candidates',()=>assert.ok(browserCandidates({},'darwin','21.6.0').some(p=>p.includes('Google Chrome'))))
test('new macOS and Linux use bundled Chromium',()=>{assert.deepEqual(browserCandidates({},'darwin','22.0.0'),[]);assert.deepEqual(browserCandidates({},'linux','6.0'),[])})
