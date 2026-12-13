import {useState, type ReactNode} from 'react'
import {observer} from 'mobx-react-lite'
import {Badge, Button, Empty, Input, Segmented, Table, Tag, Tooltip} from 'antd'
import {
  AndroidOutlined, ApiOutlined, AppleOutlined, ArrowRightOutlined, CheckCircleFilled, CloseCircleFilled,
  CloudServerOutlined, CodeOutlined, CopyOutlined, EditOutlined, EyeInvisibleOutlined, EyeOutlined, GlobalOutlined,
  KeyOutlined, LinkOutlined, LockOutlined, ReloadOutlined, SearchOutlined, SafetyCertificateOutlined,
  TeamOutlined, ThunderboltOutlined, UserAddOutlined, UserOutlined, WechatFilled
} from '@ant-design/icons'
import {fmt, pad, methods, channels, policies, denied, type ChannelConfig} from '../store/data'
import type {ConsoleModel} from '../store/model'

type Props={c:ConsoleModel}

export const ProjectAuthView=observer(function ProjectAuthView({c}:Props){
  const {p}=c
  const {auth}=p
  const [revealed,setRevealed]=useState(false)
  const [probe,setProbe]=useState('')
  const copy=(label:string,value:string)=>{
    void navigator.clipboard?.writeText(value).catch(()=>{})
    c.flash('已复制 '+label)
  }
  const maskedSecret=auth.appSecret.slice(0,10)+'••••••••••••'+auth.appSecret.slice(-4)
  const probed=probe?p.accounts.find(a=>String(a.uid)===probe||a.account.toLowerCase()===probe.toLowerCase()):null
  const probeWhy=probed?denied(p,probed):''
  const probeServer=probed?c.server(probed.sid):null
  const flow:[string,string,string][]=[
    ['1. 平台创建账号',auth.requirePlatformAccount?'强制先在平台建号':'允许按需自动建号','游戏账号页可创建并分配区服'],
    ['2. 客户端登录鉴权','签发一次性 Token','有效期 '+auth.tokenTtl+' 秒'],
    ['3. 游戏服服务端验票',auth.signAlgo+' 签名校验',auth.ipWhitelist.length?'已限制 '+auth.ipWhitelist.length+' 条白名单 IP':'未限制调用 IP'],
    ['4. 校验通过进入游戏','返回区服网关地址','当前开放 '+c.openCount(p)+' / '+p.servers.length+' 个区服']
  ]
  return <>
    <section className="surface auth-flow" aria-label="账号鉴权进入游戏流程">
      {flow.map(([step,sub,note])=><div key={step} className="flow-step">
        <b>{step}</b><span>{sub}</span><small>{note}</small>
      </div>)}
    </section>
    <div className="auth-grid">
      <section className="surface auth-card">
        <div className="rule-title"><LockOutlined/>项目接入凭证
          <Tag color={p.enabled?'success':'default'} variant="filled" className="auth-tag">{p.enabled?'鉴权已生效':'项目已停用'}</Tag>
        </div>
        <p className="auth-hint">每个项目拥有独立的 AppKey 与 AppSecret。游戏服调用平台验票接口时须携带签名，严禁将 AppSecret 暴露给客户端。</p>
        <div className="cred-list">
          <div className="cred-row">
            <small>项目 ID</small>
            <div className="cred-val"><code>{p.id}</code>
              <Tooltip title="复制项目 ID"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('项目 ID',p.id)}/></Tooltip>
            </div>
          </div>
          <div className="cred-row">
            <small>AppKey（公开标识）</small>
            <div className="cred-val"><code>{auth.appKey}</code>
              <Tooltip title="复制 AppKey"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('AppKey',auth.appKey)}/></Tooltip>
            </div>
          </div>
          <div className="cred-row">
            <small>AppSecret（服务端签名密钥）</small>
            <div className="cred-val"><code>{revealed?auth.appSecret:maskedSecret}</code>
              <Tooltip title={revealed?'隐藏密钥':'显示密钥'}>
                <Button size="small" type="text" icon={revealed?<EyeInvisibleOutlined/>:<EyeOutlined/>} onClick={()=>setRevealed(!revealed)}/>
              </Tooltip>
              <Tooltip title="复制 AppSecret"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('AppSecret',auth.appSecret)}/></Tooltip>
            </div>
          </div>
        </div>
        <div className="auth-foot">
          <span>上次更新：{auth.secretUpdatedAt}</span>
          <Button danger size="small" icon={<ReloadOutlined/>} onClick={()=>c.rotateSecret()}>重置密钥</Button>
        </div>
      </section>
      <section className="surface auth-card">
        <div className="rule-title"><LinkOutlined/>链接与鉴权策略</div>
        <p className="auth-hint">客户端通过平台入口完成账号注册与登录，游戏服通过验票接口校验令牌后放行进入。</p>
        <div className="cred-list">
          <div className="cred-row">
            <small>客户端登录入口</small>
            <div className="cred-val"><code title={auth.loginEndpoint}>{auth.loginEndpoint}</code>
              <Tooltip title="复制链接"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('客户端登录入口',auth.loginEndpoint)}/></Tooltip>
            </div>
          </div>
          <div className="cred-row">
            <small>游戏服验票接口</small>
            <div className="cred-val"><code title={auth.verifyEndpoint}>{auth.verifyEndpoint}</code>
              <Tooltip title="复制链接"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('游戏服验票接口',auth.verifyEndpoint)}/></Tooltip>
            </div>
          </div>
          <div className="cred-row">
            <small>状态变更回调 URL</small>
            <div className="cred-val"><code title={auth.callbackUrl||'未配置'}>{auth.callbackUrl||'未配置'}</code>
              {auth.callbackUrl&&<Tooltip title="复制链接"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('回调 URL',auth.callbackUrl)}/></Tooltip>}
            </div>
          </div>
        </div>
        <div className="auth-badges">
          <span><b>签名算法</b>{auth.signAlgo}</span>
          <span><b>令牌有效期</b>{auth.tokenTtl} 秒</span>
          <span><b>前置建号</b>{auth.requirePlatformAccount?'必须平台建号':'不限制'}</span>
        </div>
        <div className="ip-row">
          <small>游戏服 IP 白名单</small>
          <div>{auth.ipWhitelist.length?auth.ipWhitelist.map(ip=><Tag key={ip}>{ip}</Tag>):<span className="muted-inline">未限制（允许任意来源调用）</span>}</div>
        </div>
      </section>
    </div>
    <section className="surface auth-probe">
      <div className="section-title">
        <h2><ApiOutlined/> 游戏服验票与进入测试</h2>
        <Button type="link" icon={<UserAddOutlined/>} onClick={()=>{c.go('accounts');c.createAccount()}}>去创建平台账号</Button>
      </div>
      <div className="probe-body">
        <div className="probe-input">
          <Input prefix={<SearchOutlined/>} allowClear placeholder="输入平台账号或 UID，验证是否可签发令牌进入游戏服"
            value={probe} onChange={e=>setProbe(e.target.value.trim())}/>
          {p.accounts.length>0&&!probe&&<Button type="link" onClick={()=>setProbe(String(p.accounts[0].uid))}>试用 UID {p.accounts[0].uid} <ArrowRightOutlined/></Button>}
        </div>
        {probe&&(!probed?<div className="verdict">
          <span>未找到平台账号「{probe}」</span>
          <b className="deny"><CloseCircleFilled/> {auth.requirePlatformAccount?'拦截进入：请先在平台创建账号':'未匹配到账号'}</b>
        </div>:<div className="verdict probe-verdict">
          <div>
            <b>{probed.account}（UID {probed.uid}）</b>
            <span className="probe-meta">目标区服：{c.serverName(probed.sid)} · 网关 <code>{probeServer?.endpoint||'未配置'}</code></span>
            {!probeWhy&&<span className="probe-meta">模拟签发 Token：<code>gt_{p.id.toLowerCase()}_{probed.uid}_{auth.tokenTtl}s</code>（{auth.signAlgo}）</span>}
          </div>
          <b className={probeWhy?'deny':'pass'}>{probeWhy?<CloseCircleFilled/>:<CheckCircleFilled/>} {probeWhy?'验票拒绝：'+probeWhy:'验票通过 · 允许进入游戏服'}</b>
        </div>)}
      </div>
    </section>
  </>
})

const platformIcon:Record<ChannelConfig['platform'],[ReactNode,string]>={
  Android:[<AndroidOutlined/>,'ch-and'],
  iOS:[<AppleOutlined/>,'ch-ios'],
  '微信小游戏':[<WechatFilled/>,'ch-wx'],
  'Web / PC':[<GlobalOutlined/>,'ch-web']
}
export const ChannelSettings=observer(function ChannelSettings({c}:Props){
  const [tab,setTab]=useState(0)
  const {p}=c
  const all=p.channelConfigs
  const q=c.query.trim().toLowerCase()
  const counts=[
    all.length,
    all.filter(x=>x.enabled).length,
    all.filter(x=>x.reviewMode).length,
    all.filter(x=>!x.enabled).length
  ]
  const labels=['全部渠道','已启用','提审中','已停用']
  const list=all.filter(ch=>{
    if(tab===1&&!ch.enabled)return false
    if(tab===2&&!ch.reviewMode)return false
    if(tab===3&&ch.enabled)return false
    if(!q)return true
    return ch.name.toLowerCase().includes(q)||ch.code.toLowerCase().includes(q)||
      ch.version.toLowerCase().includes(q)||ch.cdnUrl.toLowerCase().includes(q)||
      ch.extras.some(e=>e.key.toLowerCase().includes(q)||e.value.toLowerCase().includes(q))
  })
  const copy=(label:string,value:string)=>{
    void navigator.clipboard?.writeText(value).catch(()=>{})
    c.flash('已复制 '+label)
  }
  const copyJson=(ch:ChannelConfig)=>{
    const payload={
      project:p.id, channel:ch.code, platform:ch.platform, enabled:ch.enabled,
      version:ch.version, minVersion:ch.minVersion, cdnUrl:ch.cdnUrl,
      ...(ch.updateUrl?{updateUrl:ch.updateUrl}:{}),
      reviewMode:ch.reviewMode,
      extras:Object.fromEntries(ch.extras.map(e=>[e.key,e.value]))
    }
    copy(ch.name+' 下发 JSON',JSON.stringify(payload,null,2))
  }
  return <>
    <section className="surface ch-toolbar">
      <Segmented value={tab} onChange={setTab} options={labels.map((label,value)=>({label:label+' '+counts[value],value}))}/>
      <Input className="search" allowClear prefix={<SearchOutlined/>} placeholder="搜索渠道名、编码、版本、CDN 或配置项"
        value={c.query} onChange={e=>c.query=e.target.value}/>
    </section>
    {!list.length?<section className="surface ch-empty"><Empty description="没有匹配的渠道配置">
      <Button onClick={()=>{c.clear();setTab(0)}}>清除筛选</Button>
    </Empty></section>:<div className="ch-grid">
      {list.map(ch=>{
        const [icon,tone]=platformIcon[ch.platform]
        return <section key={ch.code} className="surface ch-card">
          <div className="ch-head">
            <span className={'ch-icon '+tone}>{icon}</span>
            <div className="ch-title">
              <div><h3>{ch.name}</h3><code>{ch.code}</code></div>
              <small>{ch.platform}</small>
            </div>
            <div className="ch-tags">
              {ch.reviewMode&&<Tag color="orange" variant="filled">提审中</Tag>}
              <Badge status={ch.enabled?'success':'default'} text={ch.enabled?'已启用':'已停用'}/>
            </div>
          </div>
          <div className="ch-ver">
            <div><small>当前版本</small><b>v{ch.version}</b></div>
            <div><small>最低强更版本</small><b>v{ch.minVersion}</b></div>
            <div><small>扩展配置</small><b>{ch.extras.length} 项</b></div>
          </div>
          <div className="cred-list">
            <div className="cred-row">
              <small>资源 CDN 地址</small>
              <div className="cred-val"><code title={ch.cdnUrl}>{ch.cdnUrl}</code>
                <Tooltip title="复制 CDN 地址"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('CDN 地址',ch.cdnUrl)}/></Tooltip>
              </div>
            </div>
            {ch.updateUrl&&<div className="cred-row">
              <small>强更 / 商店地址</small>
              <div className="cred-val"><code title={ch.updateUrl}>{ch.updateUrl}</code>
                <Tooltip title="复制更新地址"><Button size="small" type="text" icon={<CopyOutlined/>} onClick={()=>copy('更新地址',ch.updateUrl)}/></Tooltip>
              </div>
            </div>}
          </div>
          <div className="ch-extras">
            <small>渠道差异化配置</small>
            {ch.extras.length?<dl className="ch-kv">
              {ch.extras.map(item=><div key={item.key}>
                <dt title={item.key}>{item.key}</dt>
                <dd title={item.value}>{item.value||'—'}</dd>
              </div>)}
            </dl>:<span className="muted-inline">暂无自定义配置项</span>}
          </div>
          <div className="ch-foot">
            <span>更新于 {ch.updatedAt}</span>
            <div className="ch-btns">
              <Button size="small" icon={<CodeOutlined/>} onClick={()=>copyJson(ch)}>复制 JSON</Button>
              <Button size="small" type="primary" ghost icon={<EditOutlined/>} onClick={()=>c.editChannel(ch)}>编辑配置</Button>
            </div>
          </div>
        </section>
      })}
    </div>}
  </>
})

const channelIcons=[<KeyOutlined/>,<UserOutlined/>,<WechatFilled/>]
export const LoginSettings=observer(function LoginSettings({c}:Props){
  const {p}=c
  const counts=methods.map((_,i)=>p.accounts.filter(a=>a.channel===i).length)
  return <>
    <div className="channels">
      {methods.map((name,i)=><section key={i} className={'surface channel ch'+i}>
        <div className="channel-top"><span className="channel-icon">{channelIcons[i]}</span>
          <Badge status={p.login[i]?'success':'default'} text={p.login[i]?'已启用':'未启用'}/></div>
        <h2>{name}</h2><p>{channels[i]}</p>
        <div className="channel-foot"><div><small>关联账号</small><b>{fmt(counts[i])}</b></div>
          <Button onClick={()=>c.editLogin(i)}>配置</Button></div>
      </section>)}
    </div>
    <section className="surface login-events">
      <div className="section-title"><h2>最近登录记录</h2><Button type="link" onClick={()=>c.go('events')}>全部日志 <ArrowRightOutlined/></Button></div>
      <Table pagination={false} dataSource={p.events.slice(0,5)} rowKey={e=>p.events.indexOf(e)} scroll={{x:640}} columns={[
        {title:'登录时间',dataIndex:'time'}, {title:'账号',dataIndex:'account'},
        {title:'区服',render:(_,r)=>c.serverName(r.sid)}, {title:'登录方式',render:(_,r)=>methods[r.channel]},
        {title:'结果',render:(_,r)=><Badge status={r.result==='登录成功'?'success':'error'} text={r.result}/>},
        {title:'',align:'right',render:(_,r)=><Button size="small" type="link" onClick={()=>c.go('accounts',r.uid)}>查看账号</Button>}
      ]}/>
    </section>
  </>
})

export const AccessRules=observer(function AccessRules({c}:Props){
  const {p,checking,checkResult}=c
  const rows=p.servers.map(s=>({
    s,name:c.serverName(s.id),policy:policies[s.rule??p.rule],allow:p.accounts.filter(a=>a.sid===s.id&&a.white).length,
    eligible:p.accounts.filter(a=>a.sid===s.id&&!denied(p,a)).length
  }))
  return <>
    <div className="rulegrid">
      <section className="surface rule-block">
        <div className="rule-title"><SafetyCertificateOutlined/>项目默认规则</div>
        <h2>{policies[p.rule]}</h2>
        <p>{rows.filter(r=>r.s.rule===null).length} 个区服继承项目规则，{rows.filter(r=>r.s.rule!==null).length} 个区服单独设置。</p>
        <div className="rule-actions">
          <Button type="primary" onClick={()=>c.open('修改准入规则',{rule:p.rule})}>修改准入规则</Button>
          <Button type="link" onClick={()=>{c.go('accounts');c.filter=1}}>白名单 ({fmt(p.accounts.filter(a=>a.white).length)})</Button>
        </div>
      </section>
      <section className="surface rule-block">
        <div className="rule-title"><TeamOutlined/>账号准入检查</div>
        <Input prefix={<SearchOutlined/>} placeholder="输入当前项目的 UID" allowClear value={checking} onChange={e=>c.checking=e.target.value.trim()}/>
        {!checking?<p>输入 UID 即可查看登录权限和限制原因。</p>:!checkResult?<p>当前项目无此 UID</p>:
          <div className="verdict">
            <span>{checkResult.a.account} · {c.serverName(checkResult.a.sid)}</span>
            <b className={checkResult.why?'deny':'pass'}>{checkResult.why?<CloseCircleFilled/>:<CheckCircleFilled/>} {checkResult.why||'允许登录'}</b>
          </div>}
        {!checking&&p.accounts.length>0&&<Button type="link" size="small" onClick={()=>c.checking=String(p.accounts[0].uid)}>试用 UID {p.accounts[0].uid} <ArrowRightOutlined/></Button>}
      </section>
    </div>
    <section className="surface">
      <div className="section-title"><h2>区服准入</h2><span>区服规则可覆盖项目默认值，维护期间禁止登录</span></div>
      <Table dataSource={rows} rowKey="name" pagination={false} scroll={{x:750}} columns={[
        {title:'区服',dataIndex:'name'},
        {title:'规则来源',render:(_,r)=>r.s.rule===null?'继承项目':<Tag color="blue">单独设置</Tag>},
        {title:'当前规则',render:(_,r)=>!p.enabled?'项目停用':!r.s.open?'维护中':r.policy},
        {title:'白名单人数',dataIndex:'allow'},{title:'允许登录人数',dataIndex:'eligible'},
      ]} locale={{emptyText:<Empty description="请在 GMT 中管理区服"/>}}/>
    </section>
  </>
})
