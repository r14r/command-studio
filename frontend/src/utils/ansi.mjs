// Convert terminal SGR to safe text segments, never executable HTML.
const palette = ['#1e293b','#f87171','#4ade80','#facc15','#60a5fa','#e879f9','#22d3ee','#e2e8f0','#94a3b8','#fca5a5','#86efac','#fde047','#93c5fd','#f0abfc','#67e8f9','#ffffff']
function indexed(n) {
  if (!Number.isInteger(n) || n < 0 || n > 255) return undefined
  if (n < 16) return palette[n]
  if (n >= 232) { const v = 8 + 10 * (n - 232); return `rgb(${v},${v},${v})` }
  const x = n - 16, levels = [0,95,135,175,215,255]
  return `rgb(${levels[Math.floor(x/36)]},${levels[Math.floor(x/6)%6]},${levels[x%6]})`
}
export function parseAnsi(input) {
  const segments = []
  let fg, bg, bold=false, dim=false, italic=false, underline=false, strike=false, inverse=false
  const reset=()=>{fg=bg=undefined;bold=dim=italic=underline=strike=inverse=false}
  function sgr(raw) {
    const codes=raw===''?[0]:raw.split(';').map(v=>v===''?0:Number(v))
    for(let i=0;i<codes.length;i++){
      const n=codes[i]
      if(n===0)reset()
      else if(n===1)bold=true
      else if(n===2)dim=true
      else if(n===3)italic=true
      else if(n===4)underline=true
      else if(n===7)inverse=true
      else if(n===9)strike=true
      else if(n===22)bold=dim=false
      else if(n===23)italic=false
      else if(n===24)underline=false
      else if(n===27)inverse=false
      else if(n===29)strike=false
      else if(n===39)fg=undefined
      else if(n===49)bg=undefined
      else if(n>=30&&n<=37)fg=palette[n-30]
      else if(n>=90&&n<=97)fg=palette[n-90+8]
      else if(n>=40&&n<=47)bg=palette[n-40]
      else if(n>=100&&n<=107)bg=palette[n-100+8]
      else if(n===38||n===48){
        let color
        if(codes[i+1]===5){color=indexed(codes[i+2]);i+=2}
        else if(codes[i+1]===2){const rgb=codes.slice(i+2,i+5);if(rgb.length===3&&rgb.every(v=>Number.isInteger(v)&&v>=0&&v<=255))color='rgb('+rgb.join(',')+')';i+=4}
        if(color){if(n===38)fg=color;else bg=color}
      }
    }
  }
  function text(value){
    if(!value)return
    // Preserve whitespace; discard unsupported control characters.
    value=value.replace(/[\x00-\x08\x0b\x0c\x0e-\x1f\x7f-\x9f]/g,'')
    if(!value)return
    const style={}
    if(inverse){style.color=bg||'#020617';style.backgroundColor=fg||'#f1f5f9'}
    else{if(fg)style.color=fg;if(bg)style.backgroundColor=bg}
    if(bold)style.fontWeight='700'
    if(dim)style.opacity='0.65'
    if(italic)style.fontStyle='italic'
    if(underline||strike)style.textDecoration=[underline?'underline':'',strike?'line-through':''].filter(Boolean).join(' ')
    const last=segments.at(-1)
    if(last&&JSON.stringify(last.style)===JSON.stringify(style))last.text+=value
    else segments.push({text:value,style})
  }
  // CSI, OSC and other terminal control strings. Suppress incomplete trailing escapes
  // because the next poll supplies the entire cumulative output again.
  const pattern=/\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\|$)|\x1b[P^_X][\s\S]*?(?:\x1b\\|$)|\x1b\[[0-?]*[ -/]*$|\x1b[ -/]*[@-Z\\-_]|\x1b$/g
  let offset=0
  for(const match of input.matchAll(pattern)){
    text(input.slice(offset,match.index))
    if(/^\x1b\[[0-9;]*m$/.test(match[0]))sgr(match[0].slice(2,-1))
    offset=match.index+match[0].length
  }
  text(input.slice(offset))
  return segments
}
