// Directory metadata only. Each destination owns its data and its navigation.
export type Category = {id:string; name:string}
export type Entry = {label:string;url:string;kind?:'ops'}
export interface Project {
  id:string
  name:string
  category:string
  color:number
  links:Entry[]
  accountUrl:string
  gmtUrl:string
}
export interface Directory {
  categories:Category[]
  projects:Project[]
}
export type Destination = {label:string;url:string;kind:'account'|'gmt'|'ops'|'custom'}
export const defaults = {
  account:(import.meta.env.VITE_ACCOUNT_PLATFORM_URL as string | undefined) || (import.meta.env.DEV ? 'http://localhost:5174' : `${location.protocol}//${location.hostname}:5174`),
  gmt:(import.meta.env.VITE_GMT_URL as string | undefined) || (import.meta.env.DEV ? 'http://127.0.0.1:7100' : `${location.protocol}//${location.hostname}:7100`)
}
export const initial:Directory = {
  categories:[
    {id:'game',name:'游戏项目'}, {id:'ops',name:'运维工具'},
    {id:'analysis',name:'数据分析'}, {id:'other',name:'其他'}
  ],
  projects:[]
}

export function validWebUrl(value:string){
  try{
    const u=new URL(value)
    return /^https?:\/\//i.test(value)&&!!u.host&&!u.username&&!u.password
  } catch{return false}
}
function gameUrl(base:string,p:Project){
  const url=new URL(base,window.location.href)
  url.searchParams.set('project',p.id)
  url.searchParams.set('name',p.name)
  return url.href
}
export function destinations(p:Project):Destination[]{
  const out:Destination[]=[]
  if(p.category==='game'){
    out.push(
      {kind:'account',label:'账号平台',url:gameUrl(validWebUrl(p.accountUrl)?p.accountUrl:defaults.account,p)},
      {kind:'gmt',label:'GMT',url:gameUrl(validWebUrl(p.gmtUrl)?p.gmtUrl:defaults.gmt,p)}
    )
  }
  for(const entry of p.links??[]){
    if(validWebUrl(entry.url))out.push({...entry,kind:entry.kind==='ops'?'ops':'custom'})
  }
  return out
}

export function validate(p:Project):string{
  if(!p.name.trim())return '请填写项目名称'
  if(!/^[A-Z][A-Z0-9_-]{0,15}$/.test(p.id))return '项目 ID 须以英文字母开头，可使用字母、数字、下划线和短横线，最多 16 位'
  const game=p.category==='game'
  if(!game&&!p.links.length)return '请至少添加一个跳转入口'
  if(game&&[p.accountUrl,p.gmtUrl].some(u=>u&&!validWebUrl(u)))return '自定义后台地址需要完整的 HTTP 或 HTTPS 网址'
  const names=new Set(game?['账号平台','gmt']:[])
  for(const item of p.links){
    if(!item.label.trim())return '请填写入口名称'
    const key=item.label.trim().toLowerCase()
    if(names.has(key))return '同一项目内的入口名称不能重复'
    if(!validWebUrl(item.url))return '请填写完整的 HTTP 或 HTTPS 地址，网址中不能包含账号密码'
    names.add(key)
  }
  return ''
}
