type Options = { method?: string; headers?: Record<string,string>; query?: Record<string,string>; body?: unknown }
export async function api<T=unknown>(path:string,options:Options={}):Promise<T>{
 const url=new URL(path,window.location.origin)
 for(const [k,v] of Object.entries(options.query||{}))url.searchParams.set(k,v)
 const response=await fetch(url,{method:options.method||'GET',headers:options.headers,body:options.body===undefined?undefined:JSON.stringify(options.body),credentials:'same-origin',cache:'no-store'})
 const content=await response.text()
 if(!response.ok){let detail=content;try{detail=JSON.parse(content).error||content}catch{}throw Error(detail||response.statusText)}
 return JSON.parse(content) as T
}
