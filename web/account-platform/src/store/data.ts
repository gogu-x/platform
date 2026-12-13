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

// Local sample data only. No network, credentials or persistent storage.
const methods = ['账号密码', '游客登录', '微信登录']
const policies = ['开放登录', '仅白名单', '暂停登录']
const channels = ['账号注册与密码登录', '客户端自动分配游客账号', '使用微信小游戏身份登录']
const names = ['云中客','落霞','清风','云鹤','不羡仙','青山','月照松间','长风','冬白','小鹿','白露','观棋']
const aliases = ['qingyun','sunset','feng','sky','user','hill','pine','breeze','winter','deer','bailu','chess']
const fmt = (n:number) => n.toLocaleString('en-US')
const pad = (n:number) => String(n).padStart(2, '0')
function stamp(offset=0) {
  const d = new Date(Date.now() - offset * 60000)
  return [pad(d.getMonth()+1)+'-'+pad(d.getDate()),[d.getHours(), d.getMinutes(), d.getSeconds()].map(pad).join(':')].join(' ')
}
function hashHex(seed: string, len: number) {
  let h = 2166136261
  for (let i = 0; i < seed.length; i++) {
    h ^= seed.charCodeAt(i)
    h = Math.imul(h, 16777619)
  }
  let out = ''
  for (let i = 0; i < len; i++) {
    h = Math.imul(h ^ (i + 17), 2246822519) >>> 0
    out += (h % 16).toString(16)
  }
  return out
}
function makeSecret(id: string, salt = String(Date.now())) {
  return 'sk_' + id.toLowerCase() + '_' + hashHex(id + ':' + salt, 24)
}
function defaultAuth(id: string, offset = 0): ProjectAuth {
  const slug = id.toLowerCase()
  return {
    appKey: 'ak_' + slug + '_' + hashHex('key:' + id, 12),
    appSecret: makeSecret(id, 'init-' + id),
    signAlgo: 'HMAC-SHA256',
    tokenTtl: 300,
    requirePlatformAccount: true,
    loginEndpoint: `https://auth.gotree.game/v1/${slug}/login`,
    verifyEndpoint: `https://auth.gotree.game/v1/${slug}/server/verify`,
    callbackUrl: `https://gs-${slug}.gotree.game/internal/account/notify`,
    ipWhitelist: ['10.10.0.0/16', '172.18.4.12'],
    secretUpdatedAt: stamp(720 + offset * 37)
  }
}
function defaultChannels(id: string, offset = 0): ChannelConfig[] {
  const slug = id.toLowerCase()
  const minor = 4 + (offset % 3)
  return [
    {
      code: 'official', name: '官方渠道', platform: 'Android', enabled: true,
      version: `1.${minor}.2`, minVersion: `1.${minor}.0`,
      cdnUrl: `https://cdn-${slug}.gotree.game/official/v1.${minor}.2/`,
      updateUrl: `https://dl.gotree.game/${slug}/official-latest.apk`,
      reviewMode: false,
      extras: [
        {key: 'hotfixManifest', value: `https://cdn-${slug}.gotree.game/official/manifest.json`},
        {key: 'noticeUrl', value: `https://notice.gotree.game/${slug}/official`},
        {key: 'payCallback', value: `https://pay.gotree.game/${slug}/official/notify`}
      ],
      updatedAt: stamp(95 + offset * 17)
    },
    {
      code: 'vx', name: '微信小游戏', platform: '微信小游戏', enabled: true,
      version: `1.${minor}.2`, minVersion: `1.${minor}.1`,
      cdnUrl: `https://wx-cdn.gotree.game/${slug}/v1.${minor}.2/`,
      updateUrl: '',
      reviewMode: false,
      extras: [
        {key: 'wxAppId', value: `wx${hashHex('wx:' + id, 16)}`},
        {key: 'subpackageCdn', value: `https://wx-cdn.gotree.game/${slug}/subpkg/`},
        {key: 'shareTitle', value: '邀你共赴奇境，登录领好礼'}
      ],
      updatedAt: stamp(140 + offset * 23)
    },
    {
      code: 'appstore', name: 'App Store', platform: 'iOS', enabled: true,
      version: `1.${minor}.3`, minVersion: `1.${minor}.0`,
      cdnUrl: `https://ios-cdn.gotree.game/${slug}/v1.${minor}.3/`,
      updateUrl: `https://apps.apple.com/app/id6480${1000 + offset}`,
      reviewMode: offset % 2 === 0,
      extras: [
        {key: 'bundleId', value: `com.gotree.${slug}`},
        {key: 'reviewServerId', value: 'S06'},
        {key: 'iapSandbox', value: offset % 2 === 0 ? 'true' : 'false'}
      ],
      updatedAt: stamp(210 + offset * 19)
    },
    {
      code: 'taptap', name: 'TapTap', platform: 'Android', enabled: offset !== 4,
      version: `1.${minor}.1`, minVersion: `1.${minor - 1}.5`,
      cdnUrl: `https://tap-cdn.gotree.game/${slug}/v1.${minor}.1/`,
      updateUrl: `https://www.taptap.cn/app/${280000 + offset}`,
      reviewMode: false,
      extras: [
        {key: 'tapClientId', value: `tap_${slug}_${hashHex('tap:' + id, 8)}`},
        {key: 'antiAddiction', value: 'strict'}
      ],
      updatedAt: stamp(360 + offset * 11)
    }
  ]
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
function buildProject(search: string): Project {
  const query = new URLSearchParams(search)
  const id = query.get('project')?.trim().toUpperCase() || 'G1'
  const label = query.get('name')?.trim()

  const definitions: [string,string,string[],boolean[],number,number][] = [
    ['G1','修仙', ['青云山','天启峰','紫霄宗','问道谷','长生殿','归云海'], [true,true,false], 0, 3268],
    ['G2','星际远征', ['启明','银河','深空','南十字'], [true,false,true], 0, 1894],
    ['G3','山海纪', ['青丘','东海','昆仑'], [true,true,true], 1, 602],
    ['G4','浮岛物语', ['风港','云间'], [true,false,false], 1, 146],
    ['G5','极昼计划', ['黎明'], [true,true,false], 2, 79]
  ]
  const i = definitions.findIndex(([code]) => code === id)
  if (i < 0) {
    return {id, name:label || id, color:0, enabled:true, login:[true,false,false], rule:2,
      auth:defaultAuth(id, 0), channelConfigs:defaultChannels(id, 0), servers:[], accounts:[], events:[], log:[]}
  }
  const [,defaultName,zones,login,rule,n] = definitions[i]
  const name = label || defaultName
  const slug = id.toLowerCase()
  const servers = zones.map((name,j)=>({
    id:j+1, name, endpoint:`wss://${slug}-s${pad(j+1)}.gotree.game:${8441+j}`,
    open: !(i===0 && j===4 || i===2 && j===2), rule:i===0&&j===5?1:null, test:j===zones.length-1
  }))
  const p:Project = { id, name, color:i, enabled:i!==4, login, rule, auth:defaultAuth(id, i), channelConfigs:defaultChannels(id, i), servers, accounts:[], events:[], log:[] }
  for(let j=0;j<n;j++) {
    const k=j%12, sid=j%zones.length+1, channel=[0,1,0,2,0,0][(j+Math.floor(j/6))%6]
    const a:Account={ uid:10001+i*10000+j, account:aliases[k]+'_'+(j+21), name:names[k]+(j<12?'':j), sid, channel:login[channel]?channel:0,
      blocked:j%19===8, white:(j*7)%17<4 || j===5,
      last:stamp(3+j*7), online:false }
    a.online=!denied(p,a) && (j%11<2 || j===5)
    p.accounts.push(a)
    if(j<60)p.events.push({time:a.last,uid:a.uid,sid,account:a.account,channel:a.channel,result:denied(p,a)||'登录成功'})
  }
  p.log.push({ time:stamp(120+i*3), type:'配置登录方式', target:id, detail:'登录方式 · '+methods.filter((_,j)=>login[j]).join('、'),reason:'接入配置' })
  p.log.push({ time:stamp(300+i*5), type:'配置接入鉴权', target:id, detail:'HMAC-SHA256 · 强制平台建号 · Token 300s',reason:'项目初始化接入' })
  return p
}

export { methods, policies, channels, fmt, pad, stamp, denied, makeSecret, buildProject }
