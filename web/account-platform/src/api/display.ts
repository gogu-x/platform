import { methods, policies, pad } from '../store/data'
import type { LogEntry, Project } from '../store/data'

export const bulkCodes = {
  '加入白名单': 'whitelist_add',
  '移出白名单': 'whitelist_remove',
  '限制登录': 'login_block',
  '解除限制': 'login_unblock',
  '强制下线': 'force_offline',
} as const

const operations: Record<string, string> = {
  whitelist_add: '加入白名单',
  whitelist_remove: '移出白名单',
  login_block: '限制登录',
  login_unblock: '解除限制',
  force_offline: '强制下线',
  auth_update: '配置接入鉴权',
  secret_rotate: '重置接入密钥',
  server_update: '编辑区服',
  server_create: '新增区服',
  channel_update: '编辑渠道',
  channel_create: '新增渠道',
  login_method_update: '配置登录方式',
  rule_update: '修改准入规则',
  account_create: '创建账号',
}

const results: Record<string, string> = {
  project_disabled: '项目停用',
  server_maintenance: '区服维护',
  account_blocked: '账号受限',
  method_disabled: '方式停用',
  login_paused: '暂停登录',
  whitelist_required: '未在白名单',
  login_success: '登录成功',
  channel_unavailable: '渠道未配置、未启用或不匹配',
  invalid_credential: '渠道凭证无效',
  account_missing: '账号不存在',
  wrong_password: '密码错误',
  server_required: '请选择区服',
}

const errors: Record<number, string> = {
  [-2]: '请求参数有误，请检查填写的内容',
  [-1001]: '未获得授权，请检查项目权限和渠道配置',
  [-1002]: '账号正在登录',
  [-1003]: '区服不存在',
  [-2001]: '账号已存在',
  [-2002]: '密码错误',
  [-2003]: '平台服务异常，请稍后重试',
  [-2004]: '账号不存在',
  [-2005]: '登录已过期，请重新登录',
  [-2006]: '记录不存在',
  [-2007]: '记录已存在，请检查编号或名称',
  [-7001]: '订单不存在',
}

export function errorText(code: number | undefined, status: number) {
  return (code !== undefined && errors[code]) || ('请求失败（' + (code ?? status) + '）')
}

export function resultText(code: string) {
  return Object.hasOwn(results, code) ? results[code] : code
}

export function displayLog(entry: LogEntry): LogEntry {
  // Existing snapshots may contain localized text instead of operation codes.
  if (!Object.hasOwn(operations, entry.type)) return entry
  const { type: op, params: p = {} } = entry
  const type = operations[op]
  let { target, detail } = entry
  switch (op) {
    case 'auth_update':
      detail = `${p.algorithm} · Token ${p.ttl}s`
      break
    case 'secret_rotate':
      detail = '已轮换 AppSecret，旧密钥失效'
      break
    case 'server_create':
    case 'server_update':
      target = `S${pad(Number(target))} · ${p.name}`
      detail = `${p.open ? '开放' : '维护'} · ${p.endpoint}`
      break
    case 'channel_create':
    case 'channel_update':
      target = `${p.name} (${target})`
      detail = `v${p.version} · ${p.extras} 项扩展配置`
      break
    case 'login_method_update':
      target = methods[Number(target)] ?? `登录方式 ${target}`
      detail = p.enabled ? '启用' : '停用'
      break
    case 'rule_update':
      detail = policies[Number(p.rule)] ?? `规则 ${p.rule}`
      break
    case 'account_create':
      target = 'UID ' + target
      detail = `[${p.channel}] S${pad(Number(p.server))} / ${p.account}`
      break
    default:
      target = `共 ${target} 个账号`
      detail = type
  }
  return { ...entry, type, target, detail }
}

export function displaySnapshot(project: Project): Project {
  return {
    ...project,
    events: (project.events ?? []).map(e => ({ ...e, result: resultText(e.result) })),
    log: (project.log ?? []).map(displayLog),
  }
}
