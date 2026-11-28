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
