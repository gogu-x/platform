import {authorization} from '../sso'
import type { Directory } from '../store/directory'

const base = (import.meta.env.VITE_PLATFORM_API as string | undefined)?.replace(/\/$/, '') || ''

export async function fetchDirectory(): Promise<Directory | null> {
  try {
    const res = await fetch(`${base}/api/v1/directory`, { headers: { ...authorization(), Accept: 'application/json' } })
    if (!res.ok) return null
    return (await res.json()) as Directory
  } catch {
    return null
  }
}

export async function saveDirectory(dir: Directory): Promise<boolean> {
  try {
    const res = await fetch(`${base}/api/v1/directory`, {
      method: 'PUT',
      headers: { ...authorization(), 'Content-Type': 'application/json' },
      body: JSON.stringify(dir),
    })
    return res.ok
  } catch {
    return false
  }
}
