import { makeAutoObservable, runInAction } from 'mobx'
import { platformApi } from '../api/client'
import { defaultChannelCode, buildProject, denied, makeSecret, methods, pad, policies, stamp } from './data'
import type { Account, ChannelConfig, ChannelExtra, Project, Server } from './data'

export type Page = 'auth'|'channels'|'login'|'rules'|'accounts'|'events'|'log'
export type BulkAction = keyof typeof import('../api/display').bulkCodes
type DialogName = BulkAction | '账号详情'|'修改准入规则'|'配置登录方式'|'配置接入鉴权'|'重置密钥'|'创建账号'|'新增渠道'|'编辑渠道'|'重置演示'

interface FormValues {
  id:string|number
  name:string
  endpoint:string
  open:boolean
  test:boolean
  rule:number|null
  i:number
  on:boolean
  signAlgo:'HMAC-SHA256'|'Ed25519'
  tokenTtl:number
  requirePlatformAccount:boolean
  loginEndpoint:string
  verifyEndpoint:string
  callbackUrl:string
  ipText:string
  account:string
  nickname:string
  password:string
  sid:number
  channel:number
  white:boolean
  channelCode:string
  channelName:string
  platform:ChannelConfig['platform']
  channelEnabled:boolean
  version:string
  minVersion:string
  cdnUrl:string
  updateUrl:string
  reviewMode:boolean
  extras:ChannelExtra[]
  reason:string
}
const initialForm:FormValues = {
  id:'', name:'', endpoint:'', open:false, test:true, rule:null, i:0, on:false,
  signAlgo:'HMAC-SHA256', tokenTtl:300, requirePlatformAccount:true,
  loginEndpoint:'', verifyEndpoint:'', callbackUrl:'', ipText:'',
  account:'', nickname:'', password:'', sid:0, channel:0, white:false,
  channelCode:'', channelName:'', platform:'Android', channelEnabled:true,
  version:'1.0.0', minVersion:'1.0.0', cdnUrl:'', updateUrl:'', reviewMode:false, extras:[],
  reason:''
}
const tabs:Record<Page,string[]> = {
  accounts:['全部账号','白名单','已限制'],
  events:['全部记录','登录成功','登录失败'], log:['全部记录'], rules:[], login:[], auth:[], channels:[]
}

export class ConsoleModel {
  p: Project
  onlineMode = false
  page: Page = 'accounts'
  query = ''
  filter = 0
  zone = 0
  current = 1
  size = 10
  selected: number[] = []
  panel: DialogName|'' = ''
  form = {...initialForm}
  targets:Account[] = []
  error = ''
  notice = ''
  checking = ''
  trial:string|null = null
  private resetTimer?:number

  constructor(search = window.location.search) {
    this.p = buildProject(search)
    makeAutoObservable(this, {}, {autoBind:true})
    void this.syncFromServer()
  }

  async syncFromServer() {
    try {
      const snap = await platformApi.snapshot(this.p.id, this.p.name)
      runInAction(() => {
        this.p = snap
        this.onlineMode = true
      })
    } catch {
      runInAction(() => {
        this.onlineMode = false
      })
    }
  }

  get tabs(){return tabs[this.page]}
  get zoneOptions(){return [{value:0,label:'全部区服'},...this.p.servers.map(s=>({value:s.id,label:this.serverName(s.id)}))]}
  get isAccount(){return this.page==='accounts'}
  get focus():Account|undefined{return this.targets[0]}
  get checkResult(){const a=this.p.accounts.find(a=>String(a.uid)===this.checking);return a?{a, why:denied(this.p,a)}:null}
  get impact(){
    const f=this.form
    const p=this.p
    const after={...p}
    switch(this.panel){

      case '修改准入规则':after.rule=f.rule??p.rule;break
      case '配置登录方式':after.login=p.login.map((v,i)=>i===f.i?f.on:v);break
      default:return null
    }
    const diff={lost:0,gain:0,offline:0}
    for(const a of p.accounts){
      const oldReason=denied(p,a),newReason=denied(after,a)
      if(!oldReason && newReason)diff.lost++
      if(oldReason && !newReason)diff.gain++
      if(a.online && newReason)diff.offline++
    }
    return diff
  }

  go(page:Page,query:string|number=''){
    this.close()
    this.page=page
    this.clear()
    this.query=String(query)
    window.scrollTo(0,0)
  }
  clear(){this.filter=0;this.zone=0;this.query='';this.repage();this.checking=''}
  repage(){this.current=1;this.selected=[]}
  next(n:number){this.current=n;this.selected=[]}
  server(id:number){return this.p.servers.find(s=>s.id===id)}
  serverName(id:number){return 'S'+pad(id)+' · '+(this.server(id)?.name??'未知区服')}
  online(p:Project){return p.accounts.reduce((n,a)=>n+Number(a.online),0)}
  openCount(p:Project){return p.servers.filter(s=>s.open).length}
  count(s:Server,online=false){return this.p.accounts.filter(a=>a.sid===s.id&&(!online||a.online)).length}
  identity(p:Project){return p.id+' · '+p.name}
  flash(msg:string){
    window.clearTimeout(this.resetTimer)
    this.notice=msg
    this.resetTimer=window.setTimeout(()=>this.notice='',3200)
  }
  open(panel:DialogName,form:Partial<FormValues>={},targets:Account[]=[]){
    this.close()
    this.panel=panel
    this.form={...initialForm,...form}
    this.targets=targets
  }
  close(){this.panel='';this.error='';this.targets=[];this.trial=null}
  editAuth(){
    const a=this.p.auth
    this.open('配置接入鉴权',{
      signAlgo:a.signAlgo, tokenTtl:a.tokenTtl, requirePlatformAccount:a.requirePlatformAccount,
      loginEndpoint:a.loginEndpoint, verifyEndpoint:a.verifyEndpoint, callbackUrl:a.callbackUrl,
      ipText:a.ipWhitelist.join('\n')
    })
  }
  rotateSecret(){this.open('重置密钥')}
  get channelCodeOptions() {
    if (!this.onlineMode) return []
    const configured = new Map(this.p.channelConfigs.map(ch => [ch.code.trim().toLowerCase(), ch]))
    return (this.p.providerCodes ?? []).map(value => {
      const ch = configured.get(value)
      const label = ch ? `${value} · ${ch.name}（已配置${ch.enabled ? '' : '，已停用'}）` : value
      return { value, label, disabled: !!ch }
    })
  }
  get canCreateChannel() {
    return this.channelCodeOptions.some(option => !option.disabled && option.value === this.form.channelCode)
  }
  get channelCreationHint() {
    if (!this.onlineMode || !this.p.providerCodes) return '未获取到平台渠道列表，请刷新重试'
    if (!this.p.providerCodes.length) return '平台尚未注册渠道'
    return ''
  }
  editChannel(ch?:ChannelConfig){
    if(ch){
      this.open('编辑渠道',{
        channelCode:ch.code, channelName:ch.name, platform:ch.platform, channelEnabled:ch.enabled,
        version:ch.version, minVersion:ch.minVersion, cdnUrl:ch.cdnUrl, updateUrl:ch.updateUrl,
        reviewMode:ch.reviewMode, extras:ch.extras.map(item=>({...item}))
      })
    }else{
      if (this.channelCreationHint) return
      this.open('新增渠道',{
        channelCode:'', channelName:'', platform:'Android', channelEnabled:true,
        version:'1.0.0', minVersion:'1.0.0',
        cdnUrl:`https://cdn-${this.p.id.toLowerCase()}.gotree.game/custom/v1.0.0/`,
        updateUrl:'', reviewMode:false, extras:[{key:'',value:''}]
      })
    }
  }
  createAccount(){
    const firstOpen=this.p.servers.find(s=>s.open)??this.p.servers[0]
    const firstChannel=Math.max(0,this.p.login.findIndex(Boolean))
    this.open('创建账号',{sid:firstOpen?.id??0, channel:firstChannel, channelCode:defaultChannelCode, white:false})
  }
  editLogin(i:number){this.open('配置登录方式',{i,on:this.p.login[i]})}
  showAccount(a:Account){this.open('账号详情',{},[a])}
  bulk(action:BulkAction,a?:Account){
    const list=a?[a]:this.p.accounts.filter(x=>this.selected.includes(x.uid))
    if(list.length)this.open(action,{},list)
  }
  simulate(a:Account){
    if(this.onlineMode){
      void platformApi.simulateLogin(this.p.id, a.uid).then(res=>{
        runInAction(()=>{this.trial=res.result})
        void this.syncFromServer()
      }).catch(e=>this.flash(String(e)))
      return
    }
    const result=denied(this.p,a)||'登录成功'
    a.online=result==='登录成功'; a.last=stamp()
    this.p.events.unshift({time:a.last,uid:a.uid,account:a.account,sid:a.sid,channel:a.channel,result})
    this.trial=result
  }
  record(p:Project,type:string,target:string,detail:string,reason:string){
    p.log.unshift({time:stamp(),type,target,detail,reason:reason||'—'})
  }
  complete(msg:string,p=this.p){
    let off=0
    for(const a of p.accounts)if(a.online&&denied(p,a)){a.online=false;off++}
    this.close();this.selected=[]
    this.flash(msg+(off?'，已结束 '+off+' 个会话':''))
  }
  save(){
    const f=this.form,p=this.p,title=this.panel, reason=f.reason?.trim()
    this.error=''
    const fail=(msg:string)=>{this.error=msg}
    if(!title||title==='账号详情')return
    if(title==='重置演示'){location.reload();return}
    if(!reason)return fail('请填写操作原因')

    const syncRemote = (promise: Promise<unknown>, okMsg: string) => {
      void promise.then(() => {
        void this.syncFromServer()
        this.complete(okMsg)
      }).catch((e: Error) => runInAction(() => { this.error = e.message }))
    }

    if(title==='配置接入鉴权'){
      if(!f.loginEndpoint.trim()||!f.verifyEndpoint.trim())return fail('请填写客户端登录入口和游戏服验票接口地址')
      if(!Number.isSafeInteger(f.tokenTtl)||f.tokenTtl<30||f.tokenTtl>86400)return fail('令牌有效期应为 30 至 86400 秒的整数')
      const ips=f.ipText.split(/[\n,;]+/).map(s=>s.trim()).filter(Boolean)
      if(this.onlineMode){
        syncRemote(platformApi.updateAuth(p.id, {
          signAlgo:f.signAlgo, tokenTtl:f.tokenTtl, requirePlatformAccount:f.requirePlatformAccount,
          loginEndpoint:f.loginEndpoint.trim(), verifyEndpoint:f.verifyEndpoint.trim(),
          callbackUrl:f.callbackUrl.trim(), ipWhitelist:ips, reason
        }), '配置接入鉴权已保存')
        return
      }
      p.auth.signAlgo=f.signAlgo; p.auth.tokenTtl=f.tokenTtl; p.auth.requirePlatformAccount=f.requirePlatformAccount
      p.auth.loginEndpoint=f.loginEndpoint.trim(); p.auth.verifyEndpoint=f.verifyEndpoint.trim()
      p.auth.callbackUrl=f.callbackUrl.trim(); p.auth.ipWhitelist=ips
      this.record(p,'配置接入鉴权',p.id,`${f.signAlgo} · Token ${f.tokenTtl}s`,reason)
    }else if(title==='重置密钥'){
      if(this.onlineMode){
        syncRemote(platformApi.rotateSecret(p.id, reason), '密钥已重置')
        return
      }
      p.auth.appSecret=makeSecret(p.id, String(Date.now()) + Math.random())
      p.auth.secretUpdatedAt=stamp()
      this.record(p,'重置接入密钥',p.id,'已轮换 AppSecret，旧密钥失效',reason)
    }else if(title==='新增渠道'||title==='编辑渠道'){
      const code=f.channelCode.trim().toLowerCase(), name=f.channelName.trim()
      const version=f.version.trim(), minVersion=f.minVersion.trim(), cdnUrl=f.cdnUrl.trim()
      if(title==='新增渠道' && !this.canCreateChannel)return fail('请选择尚未配置的已注册渠道')
      if(!name)return fail('请填写渠道名称')
      if(!version||!minVersion)return fail('请填写当前版本号和最低兼容版本')
      if(!cdnUrl)return fail('请填写资源 CDN 地址')
      const cleanExtras:ChannelExtra[]=[]
      const seenKeys=new Set<string>()
      for(const row of f.extras){
        const k=row.key.trim(), v=row.value.trim()
        if(!k&&!v)continue
        if(!k)return fail('自定义配置项缺少配置键（Key）')
        if(seenKeys.has(k))return fail('自定义配置键「'+k+'」重复')
        seenKeys.add(k)
        cleanExtras.push({key:k,value:v})
      }
      const next:ChannelConfig={
        code, name, platform:f.platform, enabled:f.channelEnabled,
        version, minVersion, cdnUrl, updateUrl:f.updateUrl.trim(),
        reviewMode:f.reviewMode, extras:cleanExtras, updatedAt:stamp()
      }
      if(this.onlineMode){
        syncRemote(platformApi.upsertChannel(p.id, title==='新增渠道', {...next, reason}), title+'已保存')
        return
      }
      const existing=p.channelConfigs.find(item=>item.code===code)
      if(existing&&title==='新增渠道')return fail('该渠道编码已存在')
      if(existing)Object.assign(existing,next)
      else p.channelConfigs.push(next)
      this.record(p,title,`${name} (${code})`,`v${version} · ${cleanExtras.length} 项扩展配置`,reason)
    }else if(title==='创建账号'){
      const acc=f.account.trim(), nick=f.nickname.trim()
      if(!acc||acc.length<3)return fail('请填写至少 3 个字符的登录账号')
      if(!nick)return fail('请填写玩家昵称')
      if(f.channel===0&&f.password.trim().length<6)return fail('账号密码渠道需设置至少 6 位初始密码')
      if(!this.server(f.sid))return fail('请选择分配的区服')
      if(this.onlineMode){
        syncRemote(platformApi.createAccount(p.id, {
          channelCode:f.channelCode||defaultChannelCode, account:acc, nickname:nick, password:f.password.trim(), sid:f.sid, channel:f.channel, white:f.white, reason
        }), `已创建账号 ${acc}`)
        return
      }
      if(p.accounts.some(item=>item.account.toLowerCase()===acc.toLowerCase()))return fail('该登录账号已存在')
      const uid=Math.max(10000,...p.accounts.map(a=>a.uid))+1
      const created:Account={uid, account:acc, name:nick, sid:f.sid, channel:f.channel, channelCode:f.channelCode||defaultChannelCode, blocked:false, white:f.white, last:stamp(), online:false}
      p.accounts.unshift(created)
      this.record(p,'创建账号','UID '+uid,`${this.serverName(f.sid)} / ${acc}`,reason)
      this.complete(`已创建账号 ${acc}（UID ${uid}）`)
      return
    }else if(title==='配置登录方式'){
      if(!f.on&&p.login.every((v,i)=>i===f.i||!v))return fail('请至少保留一种登录方式。暂停登录请到准入规则设置')
      if(this.onlineMode){
        syncRemote(platformApi.updateLoginMethod(p.id, f.i, {on:f.on, reason}), '配置登录方式已保存')
        return
      }
      p.login[f.i]=f.on
      this.record(p,title,methods[f.i],f.on?'启用':'停用',reason)
    }else if(title==='修改准入规则'){
      if(f.rule===null)return fail('请选择准入规则')
      if(this.onlineMode){
        syncRemote(platformApi.updateRule(p.id, {rule:f.rule, reason}), '修改准入规则已保存')
        return
      }
      this.record(p,title,p.id,policies[p.rule]+' → '+policies[f.rule],reason)
      p.rule=f.rule
    }else{
      if(this.onlineMode){
        syncRemote(platformApi.bulkAccounts(p.id, {uids:this.targets.map(a=>a.uid), action:title, reason}), title+'完成')
        return
      }
      for(const a of this.targets){
        if(title==='限制登录'||title==='解除限制')a.blocked=title==='限制登录'
        if(title==='加入白名单'||title==='移出白名单')a.white=title==='加入白名单'
        if(title==='强制下线')a.online=false
        this.record(p,title,'UID '+a.uid,this.serverName(a.sid)+' / '+a.account,reason)
      }
      this.complete(title+'完成，共 '+this.targets.length+' 个账号')
      return
    }
    this.complete(title+'已保存')
  }
}
