import test from 'node:test'
import assert from 'node:assert/strict'
import { parseAnsi } from '../app/utils/ansi.mjs'
test('Composer dots and bold green DONE reset independently',()=>{
 const parts=parseAnsi('dedoc/scramble '+('\x1b[90m.\x1b[39m').repeat(50)+' \x1b[32;1mDONE\x1b[39;22m\nnext')
 assert.equal(parts.map(p=>p.text).join(''),'dedoc/scramble '+'.'.repeat(50)+' DONE\nnext')
 assert.equal(parts[1].style.color,'#94a3b8')
 assert.equal(parts[1].text,'.'.repeat(50))
 assert.deepEqual(parts[3].style,{color:'#4ade80',fontWeight:'700'})
 assert.deepEqual(parts[4].style,{})
})
test('256 colors, RGB, background and reset',()=>{
 const parts=parseAnsi('\x1b[38;5;196;48;2;1;2;3mX\x1b[0mY')
 assert.deepEqual(parts[0].style,{color:'rgb(255,0,0)',backgroundColor:'rgb(1,2,3)'})
 assert.deepEqual(parts[1].style,{})
})
test('control codes and incomplete escapes are hidden, HTML remains plain text',()=>{
 const parts=parseAnsi('\x1b[2K\x1b]8;;https://example.org\x07<a>\x1b]8;;\x07\x1b[90')
 assert.equal(parts.map(p=>p.text).join(''),'<a>')
})
