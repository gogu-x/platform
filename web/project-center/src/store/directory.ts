// Directory metadata only. Each destination owns its data and its navigation.
export type Category = {id:string; name:string}
export type Entry = {label:string;url:string}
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
type Destination = Entry & {kind:'account'|'gmt'|'custom'}
export const defaults = {
  account:(import.meta.env.VITE_ACCOUNT_PLATFORM_URL as string | undefined) || (import.meta.env.DEV ? 'http://localhost:5174' : `${location.protocol}//${location.hostname}:5174`),
  gmt:(import.meta.env.VITE_GMT_URL as string | undefined) || (import.meta.env.DEV ? 'http://127.0.0.1:7100' : `${location.protocol}//${location.hostname}:7100`)
}
// Public examples for the first visit only. Never merge them into a saved directory.
function sampleTool(category:string,id:string,name:string,color:number,links:Entry[]):Project{
  return {id,name,category,color,links,accountUrl:'',gmtUrl:''}
}
export const initial:Directory = {
  categories:[
    {id:'game',name:'游戏项目'}, {id:'ops',name:'运维工具'},
    {id:'analysis',name:'数据分析'}, {id:'other',name:'其他'}
  ],
  projects:[
    ...['修仙','星际远征','山海纪','浮岛物语','极昼计划'].map((name,i)=>({
      id:'G'+(i+1),name,category:'game',color:i,links:[],accountUrl:'',gmtUrl:''
    })),
    sampleTool('ops','OPS01','Docker',0,[
      {label:'镜像仓库',url:'https://hub.docker.com/'},{label:'使用文档',url:'https://docs.docker.com/'}
    ]),
    sampleTool('ops','OPS02','Jenkins',4,[
      {label:'项目官网',url:'https://www.jenkins.io/'},{label:'插件中心',url:'https://plugins.jenkins.io/'}
    ]),
    sampleTool('ops','OPS03','Kubernetes',2,[
      {label:'中文官网',url:'https://kubernetes.io/zh-cn/'},{label:'使用文档',url:'https://kubernetes.io/zh-cn/docs/'}
    ]),
    sampleTool('analysis','DATA01','Grafana',3,[
      {label:'项目官网',url:'https://grafana.com/'},{label:'使用文档',url:'https://grafana.com/docs/'}
    ]),
    sampleTool('analysis','DATA02','Prometheus',1,[
      {label:'项目官网',url:'https://prometheus.io/'},{label:'使用文档',url:'https://prometheus.io/docs/'}
    ])
  ]
}
export const storageKey='gotree.project-directory.v1'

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
  for(const entry of p.links){
    if(validWebUrl(entry.url))out.push({...entry,kind:'custom'})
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

export function loadDirectory(){
  try{
    const raw=localStorage.getItem(storageKey)
    if(!raw)return {directory:initial,warning:''}
    const directory:Directory=JSON.parse(raw)
    if(!Array.isArray(directory.categories)||!initial.categories.every(t=>directory.categories.some(item=>t.id===item.id))||
      !directory.categories.every(t=>typeof t.name==='string'&&typeof t.id==='string')||
      !Array.isArray(directory.projects)||!directory.projects.every(p=>
        typeof p.id==='string'&&typeof p.name==='string'&&Number.isInteger(p.color)&&p.color>=0&&p.color<5&&
        typeof p.accountUrl==='string'&&typeof p.gmtUrl==='string'&&
        directory.categories.some(t=>t.id===p.category)&&Array.isArray(p.links)&&
        p.links.every(item=>typeof item.label==='string'&&typeof item.url==='string')&&!validate(p)
      ))throw Error()
    return {directory,warning:''}
  }catch{
    return {directory:initial,warning:'当前浏览器无法读取项目目录，已展示示例项目。'}
  }
}
