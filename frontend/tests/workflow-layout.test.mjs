import test from 'node:test'
import assert from 'node:assert/strict'
import { workflowLayout } from '../src/utils/workflow-layout.mjs'
test('linear workflow uses increasing horizontal columns',()=>{
 const g=workflowLayout([{id:'a'},{id:'b'},{id:'c'}])
 assert.equal(g.edges.length,2)
 assert.ok(g.nodes[0].x<g.nodes[1].x && g.nodes[1].x<g.nodes[2].x)
 assert.equal(g.nodes[0].y,g.nodes[2].y)
})
test('parallel branches share a column and join at the next column',()=>{
 const g=workflowLayout([{id:'a'},{id:'b',depends_on:['a']},{id:'c',depends_on:['a']},{id:'d',depends_on:['b','c']}],true)
 const [a,b,c,d]=g.nodes
 assert.equal(b.x,c.x)
 assert.notEqual(b.y,c.y)
 assert.equal(a.y,d.y)
 assert.ok(a.x<b.x && b.x<d.x)
 assert.equal(g.edges.length,4)
})
test('parallel roots and long dependency routing',()=>{
 const g=workflowLayout([{id:'a'},{id:'b'},{id:'c',depends_on:['b']},{id:'d',depends_on:['a','c']}],true)
 assert.equal(g.nodes[0].x,g.nodes[1].x)
 assert.match(g.edges.find(e=>e.from==='a').path,/V4 H/)
})
test('invalid graphs rejected',()=>{
 assert.throws(()=>workflowLayout([{id:'a',depends_on:['b']}],true))
 assert.throws(()=>workflowLayout([{id:'a',depends_on:['b']},{id:'b',depends_on:['a']}],true))
})

test('compact nodes expand only while running, including parallel tasks',()=>{
 const steps=[{id:'a'},{id:'b',depends_on:['a']},{id:'c',depends_on:['a']},{id:'d',depends_on:['b','c']}]
 const idle=workflowLayout(steps,true)
 assert.ok(idle.nodes.every(n=>n.width===34&&n.height===34))
 assert.ok(idle.width<300)
 const active=workflowLayout(steps,true,new Set(['b','c']))
 const [a,b,c,d]=active.nodes
 assert.equal(a.width,34);assert.equal(d.width,34)
 assert.equal(b.width,160);assert.equal(c.width,160)
 assert.ok(b.y+b.height<c.y)
 assert.ok(a.x+a.width<b.x&&b.x+b.width<d.x)
 assert.equal(active.edges.length,4)
 assert.deepEqual(active.nodes.map(n=>n.number),idle.nodes.map(n=>n.number))
 assert.equal(workflowLayout(steps,true).width,idle.width)
})
test('numbers follow declaration order even when topology reorders steps',()=>{
 const g=workflowLayout([{id:'join',depends_on:['root']},{id:'root'}],true)
 assert.deepEqual(g.nodes.map(n=>n.number),[2,1])
})

test('details mode keeps full cards regardless of running state',()=>{
 const steps=[{id:'a'},{id:'b',depends_on:['a']},{id:'c',depends_on:['a']},{id:'d',depends_on:['b','c']}]
 const idle=workflowLayout(steps,true,new Set(),'details')
 const active=workflowLayout(steps,true,new Set(['b','c']),'details')
 assert.ok(idle.nodes.every(n=>n.width===154&&n.height===78))
 assert.deepEqual(active,idle)
 assert.equal(idle.edges.length,4)
 const compact=workflowLayout(steps,true)
 assert.ok(compact.width<idle.width)
 assert.deepEqual(compact.nodes.map(n=>n.number),idle.nodes.map(n=>n.number))
})

test('parameter columns reserve space at first consuming task',()=>{
 const steps=[{id:'a'},{id:'b',depends_on:['a']},{id:'c',depends_on:['b']}]
 const g=workflowLayout(steps,false,new Set(),'compact',[['b','c'],[]])
 assert.equal(g.columns[0].width,192)
 assert.equal(g.columns[1].width,192)
 assert.equal(g.columns[2].width,34)
 assert.equal(g.nodes[1].x,g.columns[1].x+(192-34)/2)
})
