import { ApiOutlined, DeleteOutlined, DeploymentUnitOutlined, ExclamationCircleOutlined, InfoCircleOutlined, PlusOutlined, SafetyCertificateOutlined, SettingOutlined, TeamOutlined, UserAddOutlined } from '@ant-design/icons'
import { Button, Drawer, Input, InputNumber, Radio, Select, Switch } from 'antd'
import { observer } from 'mobx-react-lite'
import type { ReactNode } from 'react'
import type { BulkAction, ConsoleModel } from '../store/model'
import { fmt, methods, policies, channels, denied, defaultChannelCode } from '../store/data'

function Group({title, info, children}: {title:string; info?:ReactNode; children: ReactNode}) {
  return <div className="gp-group">
    <div className="gp-group-title"><h3>{title}</h3>{info && <span>{info}</span>}</div>
    {children}
  </div>
}

function Note({warn = false, children}: {warn?:boolean; children:ReactNode}) {
  return <div className={warn ? 'gp-note gp-warning' : 'gp-note'}>
    {warn ? <ExclamationCircleOutlined /> : <InfoCircleOutlined />}
    <span>{children}</span>
  </div>
}

function Toggle({label, active, set, states}: {
  label:string; active:boolean; set:(active:boolean)=>void; states:[string,string]
}) {
  return <div className="gp-switch">
    <b>{label}</b><span>{states[active ? 0 : 1]}</span>
    <Switch aria-label={label} checked={active} onChange={set} />
  </div>
}

function authSettings(c:ConsoleModel) {
  const {form} = c
  return <>
    <Group title="鉴权与建号策略">
      <div className="gp-pair">
        <label>签名算法<Select value={form.signAlgo} onChange={v => form.signAlgo = v}
          options={[{value:'HMAC-SHA256', label:'HMAC-SHA256'}, {value:'Ed25519', label:'Ed25519'}]} /></label>
        <label>Token 有效期（秒）<InputNumber<number> min={30} max={86400} value={form.tokenTtl}
          onChange={v => form.tokenTtl = v ?? 300} /></label>
      </div>
      <Toggle label="强制平台建号" active={form.requirePlatformAccount}
        set={on => form.requirePlatformAccount = on} states={['开启（先建号后进服）','关闭']} />
      <Note warn={!form.requirePlatformAccount}>
        {form.requirePlatformAccount
          ? '玩家必须先在账号平台创建账号并获取登录令牌，游戏服验票通过后才允许进入。'
          : '关闭后游戏服可在未建号时自行放行，建议保持开启以统一鉴权与封禁。'}
      </Note>
    </Group>
    <Group title="项目链接配置">
      <label>客户端登录入口<Input value={form.loginEndpoint} onChange={e => form.loginEndpoint = e.target.value} placeholder="https://auth.gotree.game/v1/..." /></label>
      <label>游戏服验票接口<Input value={form.verifyEndpoint} onChange={e => form.verifyEndpoint = e.target.value} placeholder="https://auth.gotree.game/v1/.../server/verify" /></label>
      <label>状态变更回调 URL（可选）<Input value={form.callbackUrl} onChange={e => form.callbackUrl = e.target.value} placeholder="https://gs.gotree.game/internal/account/notify" /></label>
    </Group>
    <Group title="游戏服 IP 白名单" info="每行一个 IP 或 CIDR">
      <Input.TextArea rows={3} value={form.ipText} onChange={e => form.ipText = e.target.value}
        placeholder={'10.10.0.0/16\n172.18.4.12'} />
    </Group>
  </>
}

function createAccountSettings(c:ConsoleModel) {
  const {form, p} = c
  return <>
    <Note>游戏服要求玩家先在账号平台创建账号。创建完成后即可使用该账号获取令牌并进入指定区服。</Note>
    <Group title="账号信息">
      <div className="gp-pair">
        <label>登录账号<Input maxLength={32} value={form.account} onChange={e => form.account = e.target.value} placeholder="如 player_001" /></label>
        <label>玩家昵称<Input maxLength={24} value={form.nickname} onChange={e => form.nickname = e.target.value} placeholder="如 青云散人" /></label>
      </div>
      <label>所属渠道<Select value={form.channelCode || defaultChannelCode} onChange={v => form.channelCode = v}
        options={[
          {value:defaultChannelCode, label:`${defaultChannelCode}（默认/本地开发）`},
          ...p.channelConfigs.filter(ch => ch.code !== defaultChannelCode).map(ch => ({value: ch.code, label: `${ch.code}（${ch.name}）`, disabled: !ch.enabled}))
        ]} /></label>
      <label>登录方式<Select value={form.channel} onChange={v => form.channel = v}
        options={methods.map((label, value) => ({value, label: label + (p.login[value] ? '' : '（未启用）')}))} /></label>
      {form.channel === 0 && <label>初始密码<Input.Password maxLength={32} value={form.password}
        onChange={e => form.password = e.target.value} placeholder="至少 6 位字符（仅演示）" /></label>}
    </Group>
    <Group title="区服与权限">
      <label>分配区服<Select value={form.sid || undefined} placeholder="请选择区服" onChange={v => form.sid = v}
        options={p.servers.map(s => ({value: s.id, label: c.serverName(s.id) + (s.open ? '' : ' · 维护中')}))} /></label>
      <Toggle label="加入白名单" active={form.white} set={on => form.white = on} states={['是','否']} />
    </Group>
  </>
}

function channelConfigSettings(c:ConsoleModel) {
  const {form, panel} = c
  const editing = panel === '编辑渠道'
  const updateExtra = (index:number, field:'key'|'value', val:string) => {
    form.extras = form.extras.map((item, i) => i === index ? {...item, [field]: val} : item)
  }
  const removeExtra = (index:number) => {
    form.extras = form.extras.filter((_, i) => i !== index)
  }
  const addExtra = () => {
    form.extras = [...form.extras, {key:'', value:''}]
  }
  return <>
    <Group title="渠道信息">
      <div className="gp-pair">
        <label>渠道编码{editing
          ? <Input value={form.channelCode} disabled />
          : <Select value={form.channelCode || undefined} placeholder="请选择渠道" showSearch
              options={c.channelCodeOptions} popupMatchSelectWidth={false}
              onChange={value => form.channelCode = value} />}</label>
        <label>渠道名称<Input maxLength={24} value={form.channelName} placeholder="如 微信小游戏"
          onChange={e => form.channelName = e.target.value} /></label>
      </div>
      {!editing && c.channelCodeOptions.every(option => option.disabled) &&
        <Note>所有渠道均已配置，请在渠道列表中编辑已有配置。</Note>}
      <label>平台类型<Select value={form.platform} onChange={v => form.platform = v}
        options={['Android','iOS','微信小游戏','Web / PC'].map(v => ({value:v, label:v}))} /></label>
      <Toggle label="启用状态" active={form.channelEnabled} set={on => form.channelEnabled = on} states={['启用','停用']} />
      <Toggle label="提审模式" active={form.reviewMode} set={on => form.reviewMode = on} states={['开启（审核期）','关闭']} />
    </Group>
    <Group title="版本与 CDN 配置">
      <div className="gp-pair">
        <label>当前版本号<Input maxLength={24} value={form.version} placeholder="1.4.2"
          onChange={e => form.version = e.target.value} /></label>
        <label>最低强更版本<Input maxLength={24} value={form.minVersion} placeholder="1.4.0"
          onChange={e => form.minVersion = e.target.value} /></label>
      </div>
      <label>资源 CDN 地址<Input value={form.cdnUrl} placeholder="https://cdn.gotree.game/channel/v1.4.2/"
        onChange={e => form.cdnUrl = e.target.value} /></label>
      <label>强更 / 商店跳转地址（可选）<Input value={form.updateUrl} placeholder="https://apps.apple.com/... 或 APK 下载地址"
        onChange={e => form.updateUrl = e.target.value} /></label>
    </Group>
    <Group title="渠道差异化配置" info="自由定义该渠道独有的 Key-Value 参数">
      <div className="gp-kv-list">
        {form.extras.map((row, idx) => <div className="gp-kv-row" key={idx}>
          <Input placeholder="配置键，如 wxAppId" value={row.key} aria-label={'配置键 ' + (idx + 1)}
            onChange={e => updateExtra(idx, 'key', e.target.value)} />
          <Input placeholder="配置值" value={row.value} aria-label={'配置值 ' + (idx + 1)}
            onChange={e => updateExtra(idx, 'value', e.target.value)} />
          <Button type="text" danger icon={<DeleteOutlined />} aria-label={'删除配置项 ' + (idx + 1)}
            onClick={() => removeExtra(idx)} />
        </div>)}
        <Button type="dashed" block icon={<PlusOutlined />} onClick={addExtra}>添加自定义配置项</Button>
      </div>
    </Group>
  </>
}

function channelSettings(c:ConsoleModel) {
  const {form, p} = c
  const count = p.accounts.filter(a => a.channel === form.i).length
  return <Group title={methods[form.i]} info={'关联 ' + fmt(count) + ' 个账号'}>
    <div className="gp-caption">{channels[form.i]}</div>
    <Toggle label="启用状态" active={form.on} set={on => form.on = on} states={['启用','停用']} />
    {!form.on && <Note warn>停用此渠道会结束该渠道下的现有会话，并阻止新的登录。</Note>}
  </Group>
}

function ruleSettings(c:ConsoleModel) {
  const {form, p} = c
  const inherited = p.servers.filter(s => s.rule === null).length
  const hints = ['通过账号和渠道校验后即可登录。','仅允许白名单中的账号登录。','所有账号都将无法登录。']
  return <Group title="项目默认规则" info={inherited + ' 个区服继承此规则'}>
    <Radio.Group className="gp-policy" name="rule" value={form.rule} onChange={e => form.rule = Number(e.target.value)}>
      {policies.map((rule,i) => <Radio key={i} value={i}>
        <b>{rule}</b>{p.rule === i && <span className="gp-current">当前</span>}
        <span className="gp-hint">{hints[i]}</span>
      </Radio>)}
    </Radio.Group>
    <Note>仅修改继承项目规则的区服。账号限制和维护状态优先于白名单，失去准入资格的会话将结束。</Note>
  </Group>
}

function accountDetails(c:ConsoleModel) {
  const {focus, p} = c
  if (!focus) return null
  const actions: BulkAction[] = [
    focus.white ? '移出白名单' : '加入白名单',
    focus.blocked ? '解除限制' : '限制登录',
    '强制下线'
  ]
  const blocked = denied(p,focus)
  return <>
    <div className="gp-profile">
      <div>
        <b>{focus.name}</b>
        <span className={'gp-status' + (focus.online ? ' gp-online' : '')}>{focus.online ? '在线' : '离线'}</span>
      </div>
      <span>UID {focus.uid}　·　{c.serverName(focus.sid)}</span>
    </div>
    <Group title="账号信息">
      <dl className="gp-data">
        <dt>所属区服</dt><dd>{c.serverName(focus.sid)}</dd>
        <dt>区服网关</dt><dd>{c.server(focus.sid)?.endpoint || '未配置'}</dd>
        <dt>所属渠道</dt><dd>{focus.channelCode || defaultChannelCode}</dd>
        {focus.openId && <><dt>渠道 OpenID</dt><dd>{focus.openId}</dd></>}
        <dt>登录账号</dt><dd>{focus.account}</dd>
        <dt>登录方式</dt><dd>{methods[focus.channel]}</dd>
        <dt>登录准入</dt><dd className={blocked ? 'gp-negative' : 'gp-positive'}>{blocked || '允许登录'}</dd>
        <dt>白名单</dt><dd>{focus.white ? '是' : '否'}</dd>
        <dt>最近登录尝试</dt><dd>{focus.last}</dd>
      </dl>
    </Group>
      <Group title="账号操作">
        <div className="gp-actions">{actions.map(action =>
          <Button key={action} danger={action === '限制登录' || action === '强制下线'} onClick={() => c.bulk(action,focus)}>{action}</Button>
        )}</div>
      </Group>
      <Group title="平台验票 & 进入游戏测试">
        <div className="gp-caption">模拟玩家使用此平台账号签发令牌并经游戏服验票进入，结果将写入登录日志。</div>
        <div className="gp-actions">
          <Button onClick={() => c.simulate(focus)}>模拟验票进入</Button>
          {c.trial && <b className={blocked ? 'gp-negative' : 'gp-positive'} role="status">{c.trial}</b>}
        </div>
      </Group>
  </>
}

function panelBody(c: ConsoleModel) {
  switch(c.panel) {
    case '配置接入鉴权': return authSettings(c)
    case '重置密钥': return <Note warn>重置后将立即生成新的 AppSecret，旧密钥将失效。请同步更新所有游戏服配置以免验票失败。</Note>
    case '新增渠道':
    case '编辑渠道': return channelConfigSettings(c)
    case '创建账号': return createAccountSettings(c)
    case '配置登录方式': return channelSettings(c)
    case '修改准入规则': return ruleSettings(c)
    case '账号详情': return accountDetails(c)
    case '重置演示': return <Note warn>将还原初始模拟数据，本次预览中的修改会清空。</Note>
    default: return <Group title="目标账号" info={'已选择 ' + c.targets.length + ' 人'}>
      <Note warn={c.panel === '限制登录' || c.panel === '强制下线'}>
        {c.panel === '限制登录' ? '账号将被禁止登录，当前有效会话会同时结束。' :
          c.panel === '强制下线' ? '立即结束当前会话，不限制账号再次登录。' :
          '账号仍须满足区服状态、登录渠道和准入规则。'}
      </Note>
      <div className="gp-table"><table>
        <thead><tr><th>账号 / UID</th><th>区服</th><th>在线状态</th></tr></thead>
        <tbody>{c.targets.map(a => <tr key={a.uid}>
          <td><b>{a.account}</b><span>{a.uid}</span></td>
          <td>{c.serverName(a.sid)}</td><td>{a.online ? '在线' : '离线'}</td>
        </tr>)}</tbody>
      </table></div>
    </Group>
  }
}

export const Panel = observer(function Panel({ c }: { c: ConsoleModel }) {
  const { panel, impact, form } = c
  const detail = panel === '账号详情'
  const showReason = !detail && panel !== '重置演示'
  const context = panel === '重置演示' ? '本地预览' : c.identity(c.p)
  const symbol = detail ? <TeamOutlined /> : panel === '创建账号' ? <UserAddOutlined />
    : ['新增渠道','编辑渠道'].includes(panel) ? <DeploymentUnitOutlined />
    : ['配置接入鉴权','重置密钥'].includes(panel) ? <ApiOutlined />
    : ['修改准入规则','配置登录方式'].includes(panel) ? <SafetyCertificateOutlined /> : <SettingOutlined />
  return <Drawer open={!!panel} rootClassName="gp-drawer drawer" placement="right" size="min(508px, 100vw)"
    closable={{placement:'end'}} keyboard onClose={c.close} destroyOnHidden
    title={<div className="gp-heading">
      <div className="gp-icon">{symbol}</div>
      <div><span>{context}</span><h2>{panel}</h2></div>
    </div>}>
    {panel && <form className="sheet" onSubmit={e => {
      e.preventDefault()
      if (!detail) c.save()
    }}>
      <div className="gp-scroll" key={panel}>
        {panelBody(c)}
        {impact && <Group title="预计影响" info="按当前账号状态计算">
          <div className="impact">
            <div>新增限制<strong>{fmt(impact.lost)} <small>人</small></strong></div>
            <div>恢复准入<strong>{fmt(impact.gain)} <small>人</small></strong></div>
            <div>结束会话<strong className={impact.offline ? 'gp-negative' : ''}>{fmt(impact.offline)} <small>个</small></strong></div>
          </div>
        </Group>}
        {showReason && <Group title="操作原因" info="必填">
          <Input.TextArea aria-label="操作原因" value={form.reason} onChange={e => form.reason = e.target.value}
            maxLength={120} rows={3} showCount placeholder="请填写原因或工单号" />
        </Group>}
      </div>
      {c.error && <div className="gp-error" role="alert"><ExclamationCircleOutlined />{c.error}</div>}
      <div className="sheetEnd">
        <Button onClick={() => c.close()}>关闭</Button>
        {!detail && <Button htmlType="submit" type="primary" disabled={panel === '新增渠道' && !c.canCreateChannel} danger={['重置演示','重置密钥','限制登录','强制下线'].includes(panel)}>
          {panel === '重置演示' ? '确认重置' : panel === '重置密钥' ? '确认重置密钥' : panel === '创建账号' ? '创建账号' : '确认保存'}
        </Button>}
      </div>
    </form>}
  </Drawer>
})
