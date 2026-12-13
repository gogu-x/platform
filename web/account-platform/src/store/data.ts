export const defaultChannelCode = 'default'

export interface Server {
  id: number
  name: string
  endpoint: string
  open: boolean
  test: boolean
  rule: number | null
}
export interface Account {
  uid: number
  account: string
  name: string
  sid: number
  channel: number
  channelCode?: string
  openId?: string
  blocked: boolean
  white: boolean
  last: string
  online: boolean
}
export interface LoginEvent {
  time: string
  uid: number
  sid: number
  account: string
  channel: number
  result: string
}
export interface LogEntry {
  params?: Record<string, string | boolean | number>
  time: string
  type: string
  target: string
  detail: string
  reason: string
}
export interface ProjectAuth {
  appKey: string
  appSecret: string
  signAlgo: 'HMAC-SHA256' | 'Ed25519'
  tokenTtl: number
  requirePlatformAccount: boolean
  loginEndpoint: string
  verifyEndpoint: string
  callbackUrl: string
  ipWhitelist: string[]
  secretUpdatedAt: string
}
export interface ChannelExtra {
  key: string
  value: string
}
export interface ChannelConfig {
  code: string
  name: string
  platform: 'Android' | 'iOS' | '微信小游戏' | 'Web / PC'
  enabled: boolean
  version: string
  minVersion: string
  cdnUrl: string
  updateUrl: string
  reviewMode: boolean
  extras: ChannelExtra[]
  updatedAt: string
}
export interface Project {
  id: string
  name: string
  color: number
  enabled: boolean
  login: boolean[]
  rule: number
  auth: ProjectAuth
  channelConfigs: ChannelConfig[]
  providerCodes?: string[]
  servers: Server[]
  accounts: Account[]
  events: LoginEvent[]
  log: LogEntry[]
}

const methods = ['账号密码', '游客登录', '微信登录']
const policies = ['开放登录', '仅白名单', '暂停登录']
const channels = ['账号注册与密码登录', '客户端自动分配游客账号', '使用微信小游戏身份登录']
const fmt = (n:number) => n.toLocaleString('en-US')
const pad = (n:number) => String(n).padStart(2, '0')
function stamp(offset=0) {
  const d = new Date(Date.now() - offset * 60000)
  return [pad(d.getMonth()+1)+'-'+pad(d.getDate()),[d.getHours(), d.getMinutes(), d.getSeconds()].map(pad).join(':')].join(' ')
}
function denied(p:Project, a:Account) {
  const server = p.servers.find(s => s.id === a.sid)
  if (!p.enabled) return '项目停用'
  if (!server || !server.open) return '区服维护'
  if (a.blocked) return '账号受限'
  if (!p.login[a.channel]) return '方式停用'
  const rule = server.rule ?? p.rule
  if (rule === 2) return '暂停登录'
  if (rule === 1 && !a.white) return '未在白名单'
  return ''
}
export { methods, policies, channels, fmt, pad, stamp, denied }
