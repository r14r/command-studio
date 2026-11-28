// Match the backend's layer-barrier scheduler. Preserve declaration order.
export function workflowLayout(steps, parallel = false) {
  const ids = new Set(steps.map(s => s.id))
  if (ids.size !== steps.length) throw new Error('Duplicate workflow step')
  const entries = steps.map((step, i) => ({
    ...step,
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
  const nodeWidth = 154, nodeHeight = 78, gapX = 46, gapY = 18, pad = 12
  const rows = layers.reduce((max, layer) => Math.max(max, layer.length), 1)
  const height = 2 * pad + rows * nodeHeight + (rows - 1) * gapY
  const width = 2 * pad + Math.max(1, layers.length) * nodeWidth + Math.max(0, layers.length - 1) * gapX
  const nodes = layers.flatMap((layer, col) => layer.map((step, row) => ({
    ...step, x: pad + col * (nodeWidth + gapX),
    y: (height - (layer.length * nodeHeight + (layer.length - 1) * gapY)) / 2 + row * (nodeHeight + gapY),
    width: nodeWidth, height: nodeHeight
  })))
  const byID = new Map(nodes.map(n => [n.id, n]))
  const edges = nodes.flatMap(n => n.depends_on.map(id => {
    const from = byID.get(id)
    const x = from.x + nodeWidth, y = from.y + nodeHeight / 2
    const endX = n.x - 3, endY = n.y + nodeHeight / 2
    // Route long dependencies above the intervening columns, not through cards.
    const long = n.x - x > gapX + 1
    const mid = x + gapX / 2
    return { from: id, to: n.id, path: long ?
      `M${x} ${y} H${mid} V4 H${endX-gapX/2} V${endY} H${endX}` :
      `M${x} ${y} H${mid} V${endY} H${endX}` }
  }))
  return { nodes, edges, width, height }
}
