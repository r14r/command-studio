// Match the backend's layer-barrier scheduler. Number by declaration order.
export function workflowLayout(steps, parallel = false, running = new Set(), mode = 'compact', parameterUsage = []) {
  const ids = new Set(steps.map(s => s.id))
  if (ids.size !== steps.length) throw new Error('Duplicate workflow step')
  const entries = steps.map((step, i) => ({
    ...step, number: i + 1,
    depends_on: step.depends_on?.length ? [...new Set(step.depends_on)] :
      !parallel && i > 0 ? [steps[i - 1].id] : []
  }))
  const done = new Set(), layers = []
  while (done.size < entries.length) {
    const layer = entries.filter(s => !done.has(s.id) && s.depends_on.every(d => done.has(d)))
    if (!layer.length) throw new Error('Cycle or unknown workflow dependency')
    layers.push(layer)
    layer.forEach(s => done.add(s.id))
  }
  const detailed = mode === 'details'
  const gapX = detailed ? 46 : 28, gapY = detailed ? 18 : 12, pad = 12
  const sized = layers.map(layer => layer.map(s => ({
    ...s, width: detailed ? 154 : running.has(s.id) ? 160 : 34,
    height: detailed ? 78 : running.has(s.id) ? 68 : 34
  })))
  const parameterColumns=new Set(parameterUsage.map(ids=>{const indexes=layers.map((layer,i)=>layer.some(n=>ids.includes(n.id))?i:-1).filter(i=>i>=0);return indexes.length?Math.min(...indexes):0}))
  const columns = sized.map((layer,i) => ({
    width: Math.max(parameterColumns.has(i)?192:0,...layer.map(n => n.width)),
    height: layer.reduce((sum,n) => sum+n.height,0)+gapY*(layer.length-1)
  }))
  const height = 2*pad+Math.max(34,...columns.map(c=>c.height))
  const width = 2*pad+columns.reduce((sum,c)=>sum+c.width,0)+gapX*Math.max(0,columns.length-1)
  let left=pad
  const nodes=sized.flatMap((layer,col)=>{
    const column=columns[col];column.x=left;let top=(height-column.height)/2
    const placed=layer.map(n=>{
      const node={...n,column:col,x:left+(column.width-n.width)/2,y:top}
      top+=n.height+gapY;return node
    })
    left+=column.width+gapX;return placed
  })
  const byID=new Map(nodes.map(n=>[n.id,n]))
  const edges=nodes.flatMap(n=>n.depends_on.map(id=>{
    const from=byID.get(id), x=from.x+from.width,y=from.y+from.height/2
    const endX=n.x-3,endY=n.y+n.height/2
    const mid=x+gapX/2, long=n.column-from.column>1
    return {from:id,to:n.id,path:long?
      `M${x} ${y} H${mid} V4 H${endX-gapX/2} V${endY} H${endX}`:
      `M${x} ${y} H${(x+endX)/2} V${endY} H${endX}`}
  }))
  return {nodes,edges,width,height,columns,gapX,pad}
}
