import { bulkCodes, displaySnapshot, errorText, resultText } from './display'
import type { ChannelConfig, Project } from '../store/data'

const base = (import.meta.env.VITE_PLATFORM_API as string | undefined)?.replace(/\/$/, '') || ''
export let username = ''
async function session(id:string) {
  const key='pf:'+id
  const code=new URLSearchParams(location.hash.slice(1)).get('sso')
  if(code){
    history.replaceState(null,'',location.pathname+location.search)
    sessionStorage.removeItem(key)
    const res=await fetch(base+'/api/v1/sso/exchange',{method:'POST',headers:{Authorization:'Bearer '+code,'Content-Type':'application/json'},body:JSON.stringify({app:'pf',project:id})})
    if(!res.ok) throw Error('授权失败')
    sessionStorage.setItem(key,JSON.stringify(await res.json()))
  }
  const data=JSON.parse(sessionStorage.getItem(key)||'null')
  if(!data?.token) throw Error('请从项目中心进入')
  username=data.user.username
  return data.token
}

async function request<T>(projectId:string,path:string,init?:RequestInit):Promise<T>{
  const token=await session(projectId)
  const res=await fetch(base+path,{...init,headers:{'Content-Type':'application/json','X-Project-ID':projectId,Authorization:'Bearer '+token}})
  if(res.status===401){
    sessionStorage.removeItem('pf:'+projectId)
    location.reload()
  }
  const data=await res.json().catch(()=>({}))
  if(!res.ok)throw Error(errorText(data.code,res.status))
  return data as T
}

export const platformApi = {
  snapshot(projectId: string) {
    return request<Project>(projectId, '/api/v1/admin/snapshot').then(displaySnapshot)
  },
  updateAuth(projectId: string, payload: Record<string, unknown>) {
    return request(projectId, '/api/v1/admin/auth', { method: 'PUT', body: JSON.stringify(payload) })
  },
  rotateSecret(projectId: string, reason: string) {
    return request(projectId, '/api/v1/admin/auth/rotate-secret', {
      method: 'POST',
      body: JSON.stringify({ reason }),
    })
  },
  upsertChannel(projectId: string, createOnly: boolean, payload: ChannelConfig & { reason: string }) {
    const path = createOnly ? '/api/v1/admin/channels' : `/api/v1/admin/channels/${encodeURIComponent(payload.code)}`
    return request(projectId, path, { method: createOnly ? 'POST' : 'PUT', body: JSON.stringify(payload) })
  },
  updateLoginMethod(projectId: string, index: number, payload: { on: boolean; reason: string }) {
    return request(projectId, `/api/v1/admin/login-methods/${index}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },
  updateRule(projectId: string, payload: { rule: number; reason: string }) {
    return request(projectId, '/api/v1/admin/rule', { method: 'PUT', body: JSON.stringify(payload) })
  },
  createAccount(projectId: string, payload: Record<string, unknown>) {
    return request(projectId, '/api/v1/admin/accounts', { method: 'POST', body: JSON.stringify(payload) })
  },
  bulkAccounts(projectId: string, payload: { uids: number[]; action: keyof typeof bulkCodes; reason: string }) {
    return request(projectId, '/api/v1/admin/accounts/bulk', { method: 'POST', body: JSON.stringify({ ...payload, action: bulkCodes[payload.action] }) })
  },
  simulateLogin(projectId: string, uid: number) {
    return request<{ result: string }>(projectId, `/api/v1/admin/accounts/${uid}/simulate-login`, { method: 'POST' }).then(r => ({ result: resultText(r.result) }))
  },
}
