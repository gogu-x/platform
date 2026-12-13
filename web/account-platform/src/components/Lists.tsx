import type { ReactNode } from 'react'
import { runInAction } from 'mobx'
import { Observer } from 'mobx-react-lite'
import { Button, Empty, Input, Pagination, Select, Table, Tooltip } from 'antd'
import type { TableColumnsType, TableProps } from 'antd'
import {
  ClockCircleOutlined, KeyOutlined, ReloadOutlined, SafetyCertificateOutlined,
  SearchOutlined, UserOutlined, WechatOutlined,
} from '@ant-design/icons'
import { denied, fmt, methods, defaultChannelCode } from '../store/data'
import type { Account, LoginEvent, LogEntry } from '../store/data'
import type { BulkAction, ConsoleModel } from '../store/model'

const searchLabels: Record<string, string> = {
  accounts: '搜索账号、昵称或 UID',
  events: '搜索账号、UID 或登录结果',
  log: '搜索操作、对象、内容或原因',
}

function toolbar(c: ConsoleModel, counts: number[], logTypes: string[]) {
  const actions: BulkAction[] = ['加入白名单', '移出白名单', '限制登录', '解除限制', '强制下线']
  const choose = (value: number) => runInAction(() => { c.filter = value; c.repage() })

  return <>
    <div className="dl-toolbar">
      <div className="dl-views" role="group" aria-label="记录范围">
        {c.tabs.map((label, i) =>
          <button key={label} type="button" aria-pressed={i === c.filter} onClick={() => choose(i)}>
            {label}<span>{fmt(counts[i])}</span>
          </button>)}
      </div>
      <div className="dl-filters filters">
        <Input className="search" prefix={<SearchOutlined />} allowClear
          placeholder={searchLabels[c.page]} aria-label={searchLabels[c.page]} value={c.query}
          onChange={e => runInAction(() => { c.query = e.target.value; c.repage() })} />
        {(c.isAccount || c.page === 'events') &&
          <Select className="zone" aria-label="区服筛选" value={c.zone} virtual={false}
            options={c.zoneOptions} onChange={value => runInAction(() => { c.zone = value; c.repage() })} />}
        {c.page === 'log' &&
          <Select className="dl-type" aria-label="操作类型" value={c.filter}
            options={['全部操作', ...logTypes].map((label, value) => ({ label, value }))} onChange={choose} />}
        <Tooltip title="重置筛选">
          <Button icon={<ReloadOutlined />} aria-label="重置筛选" onClick={() => c.clear()} />
        </Tooltip>
      </div>
    </div>
    {c.isAccount && c.selected.length > 0 &&
      <div className="dl-bulk bulk" role="group" aria-label="批量操作">
        <span>已选 <b>{c.selected.length}</b> 人</span>
        {actions.map(action =>
          <Button key={action} size="small"
            onClick={() => c.bulk(action)}>{action}</Button>
        )}
        <Button type="link" size="small" onClick={() => runInAction(() => { c.selected = [] })}>清空</Button>
      </div>}
  </>
}

type Field<T> = [label: string, width: number, value: (record: T) => ReactNode, align?: 'right']
interface Listing<T> {
  records: T[]
  rowKey: (record: T) => string | number
  fields: Field<T>[]
  inView: (record: T, filter: number) => boolean
  selection?: TableProps<T>['rowSelection']
  logTypes?: string[]
}

function listing<T extends object>(c: ConsoleModel, options: Listing<T>) {
  const {records, rowKey, fields, selection, inView, logTypes = []} = options
  const counts = c.tabs.map((_, i) => i === 0 ? records.length : records.filter(r => inView(r, i)).length)
  const rows = c.filter ? records.filter(r => inView(r, c.filter)) : records
  const current = Math.min(c.current, Math.max(1, Math.ceil(rows.length / c.size)))
  const start = (current - 1) * c.size
  const width = fields.reduce((sum, [, w]) => sum + w, selection ? 44 : 0)
  // Cells are rendered inside Ant Design, outside the parent MobX observer.
  const columns: TableColumnsType<T> = fields.map(([title, width, cell, align]) => ({
    title, width, key: title, align, fixed: title === '操作' ? 'end' : undefined,
    render: (_, row) => <Observer>{() => <>{cell(row)}</>}</Observer>,
  }))
  const filtered = !!(c.filter || c.query || c.zone)
  const emptyText = <Empty image={Empty.PRESENTED_IMAGE_SIMPLE}
    description={filtered ? '没有符合筛选条件的记录' : '暂无记录'}>
    {filtered && <Button onClick={() => c.clear()}>清除筛选</Button>}
  </Empty>

  return <section className="dl-workspace">
    {toolbar(c, counts, logTypes)}
    <div className="dl-table scroll">
      <Table<T> columns={columns} rowKey={rowKey} dataSource={rows.slice(start, start + c.size)}
        pagination={false} locale={{ emptyText }} rowSelection={selection}
        tableLayout="fixed" scroll={{x: width}} size="small" />
    </div>
    <div className="dl-footer">
      <span aria-live="polite">
        {rows.length ? fmt(start + 1) + '–' + fmt(Math.min(start + c.size, rows.length)) + ' / ' : ''}
        共 {fmt(rows.length)} 条
      </span>
      <Pagination size="small" current={current} total={rows.length} pageSize={c.size}
        showLessItems showSizeChanger={rows.length > 10} pageSizeOptions={[10, 20, 50]}
        onChange={(page, size) => runInAction(() => {
          if (size === c.size) c.next(page)
          else { c.size = size; c.repage() }
        })} />
    </div>
  </section>
}

function identity(label: string, id: number, go: () => void, white = false) {
  return <div className="dl-identity">
    <div>
      <button type="button" title={label} onClick={go}>{label}</button>
      {white && <Tooltip title="已加入白名单"><SafetyCertificateOutlined aria-label="白名单" /></Tooltip>}
    </div>
    <span>UID {id}</span>
  </div>
}

function channel(id: number) {
  const Icon = [KeyOutlined, UserOutlined, WechatOutlined][id]
  return <span className="dl-channel"><Icon />{methods[id]}</span>
}

function status(text: string, kind: 'ok' | 'restricted') {
  return <span className={'dl-status ' + kind}>{text}</span>
}

function clipped(value: string) {
  return <Tooltip title={value}><span className="dl-clip">{value}</span></Tooltip>
}

function accounts(c: ConsoleModel, records: Account[]) {
  const detail: Field<Account>[] = [
    ['所属渠道', 96, a => <span className="dl-clip">{a.channelCode || defaultChannelCode}</span>],
    ['登录方式', 112, a => channel(a.channel)],
    ['登录准入', 122, a => {
      const why = denied(c.p, a)
      return status(why || '允许登录', why ? 'restricted' : 'ok')
    }],
  ]
  return listing(c, {
    records,
    rowKey: a => a.uid,
    inView: (a, i) => i === 1 ? a.white : a.blocked,
    fields: [
      ['登录账号 / UID', 157,
        a => identity(a.account, a.uid, () => c.showAccount(a), a.white)],
      ['所属区服', 124, a => clipped(c.serverName(a.sid))],
      ...detail,
      ['最近登录尝试', 146, a => <time>{a.last}</time>],
      ['操作', 138, a => {
        const action: BulkAction = a.blocked ? '解除限制' : '限制登录'
        return <div className="dl-actions">
          <Button type="link" size="small" onClick={() => c.showAccount(a)}>详情</Button>
          <Button type="link" size="small" onClick={() => c.bulk(action, a)}>{action}</Button>
        </div>
      }, 'right'],
    ],
    selection: {
      columnWidth: 44,
      selectedRowKeys: c.selected.slice(),
      onChange: keys => runInAction(() => { c.selected = keys.map(Number) }),
      getCheckboxProps: a => ({'aria-label': '选择 ' + a.uid}),
      getTitleCheckboxProps: () => ({'aria-label': '选择本页'}),
    },
  })
}

function events(c: ConsoleModel, records: LoginEvent[]) {
  return listing(c, {
    records,
    rowKey: e => c.p.events.indexOf(e),
    inView: (e, i) => (e.result === '登录成功') === (i === 1),
    fields: [
      ['登录账号 / UID', 170, e => identity(e.account, e.uid, () => c.go('accounts', e.uid))],
      ['所属区服', 136, e => clipped(c.serverName(e.sid))],
      ['登录方式', 120, e => channel(e.channel)],
      ['登录时间', 158, e => <time>{e.time}</time>],
      ['登录结果', 130, e => status(e.result, e.result === '登录成功' ? 'ok' : 'restricted')],
      ['操作', 99, e => <Button type="link" size="small"
        onClick={() => c.go('accounts', e.uid)}>查看账号</Button>, 'right'],
    ],
  })
}

function logs(c: ConsoleModel, records: LogEntry[], logTypes: string[]) {
  return listing(c, {
    records, logTypes,
    rowKey: r => c.p.log.indexOf(r),
    inView: (r, i) => r.type === logTypes[i - 1],
    fields: [
      ['操作时间', 151, r => <time><ClockCircleOutlined /> {r.time}</time>],
      ['操作类型', 120, r => r.type],
      ['对象', 136, r => {
        const uid = r.target.match(/^UID (\d+)$/)?.[1]
        if (uid) return <Button type="link" size="small" onClick={() => c.go('accounts', uid)}>{r.target}</Button>
        return clipped(r.target)
      }],
      ['操作内容', 224, r => clipped(r.detail)],
      ['操作原因', 190, r => clipped(r.reason)],
    ],
  })
}

export function Lists({c}: {c: ConsoleModel}) {
  const {p, zone} = c
  const q = c.query.trim().toLowerCase()
  const match = (...values: (string | number)[]) => !q || values.some(v => String(v).toLowerCase().includes(q))
  switch (c.page) {
    case 'accounts':
      return accounts(c, p.accounts.filter(a => (!zone || a.sid === zone) && match(a.uid, a.name, a.account)))
    case 'events':
      return events(c, p.events.filter(e => (!zone || e.sid === zone) && match(e.uid, e.account, e.result, e.time)))
    case 'log': {
      const source = p.log
      return logs(c, source.filter(r => match(r.target, r.type, r.detail, r.time, r.reason)),
        [...new Set(source.map(r => r.type))].sort())
    }
    default:
      return null
  }
}
