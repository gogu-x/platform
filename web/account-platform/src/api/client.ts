import { bulkCodes, displaySnapshot, errorText, resultText } from './display'
import type { ChannelConfig, Project, Server } from '../store/data'

const base = (import.meta.env.VITE_PLATFORM_API as string | undefined)?.replace(/\/$/, '') || ''
const tokenCache = new Map<string, string>()

async function ensureProjectToken(projectId: string, name?: string, force = false): Promise<string> {
  if (!force) {
    const cached = tokenCache.get(projectId)
    if (cached) return cached
  }
  const res = await fetch(`${base}/api/v1/project/handshake`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
    body: JSON.stringify({ project_id: projectId, name: name || '', scope: 'admin' }),
  })
  const data = (await res.json().catch(() => ({}))) as { token?: string; code?: number }
  if (!res.ok || !data.token) {
    throw new Error(errorText(data.code, res.status))
  }
  tokenCache.set(projectId, data.token)
  return data.token
}

async function request<T>(projectId: string, path: string, init?: RequestInit, name?: string): Promise<T> {
  for (let attempt = 0; attempt < 2; attempt++) {
    const token = await ensureProjectToken(projectId, name, attempt === 1)
    const res = await fetch(`${base}${path}`, {
      ...init,
      headers: {
        'Content-Type': 'application/json',
        Accept: 'application/json',
        Authorization: `Bearer ${token}`,
        ...(init?.headers || {}),
      },
    })
    if (res.status === 401 && attempt === 0) continue
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      throw new Error(errorText(data.code, res.status))
    }
    return data as T
  }
  throw new Error(errorText(-1001, 401))
}

export const platformApi = {
  snapshot(projectId: string, name?: string) {
    const q = name ? `?name=${encodeURIComponent(name)}` : ''
    return request<Project>(projectId, `/api/v1/admin/snapshot${q}`, undefined, name).then(displaySnapshot)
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
