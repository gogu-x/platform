import {useEffect,useState,type ReactNode} from 'react'
import {Alert,Button,Drawer,Dropdown,Empty,Form,Input,Select,Spin,Switch,Tag,message} from 'antd'
import type {MenuProps} from 'antd'
import {
 ArrowLeftOutlined,DownOutlined,EditOutlined,LockOutlined,LogoutOutlined,MenuOutlined,
 PlusOutlined,SearchOutlined,TeamOutlined,UserOutlined
} from '@ant-design/icons'
import {permissions} from './permissions'
import type {Destination,Project} from './store/directory'

type User={username:string;admin:boolean;disabled:boolean;pf:string[];operators:string[];approvers:string[];permissions:string[];project_ids:string[]}
const base=(import.meta.env.VITE_PLATFORM_API||'').replace(/\/$/,'')
export let current:User
export const authorization=()=>({Authorization:'Bearer '+sessionStorage.getItem('center')})
function clear(){sessionStorage.removeItem('center');location.reload()}
function errMessage(e:unknown){return e instanceof Error?e.message:String(e)}
async function api(path:string,body?:unknown,method=body?'POST':'GET'){
 let res:Response
 try{
  res=await fetch(base+'/api/v1/sso/'+path,{method,headers:{...authorization(),'Content-Type':'application/json'},body:JSON.stringify(body)})
 }catch{
  throw Error('无法连接认证服务，请检查网络或服务状态')
 }
 if(res.status===401&&path!=='login')clear()
 if(!res.ok)throw Error(
  res.status===429?'尝试次数过多，请稍后再试'
  :path==='login'?'账号或密码错误'
  :path==='ticket'?(res.status===403?'没有该入口的访问权限':'申请登录票据失败，请重新打开入口')
  :res.status===409?'账号已存在'
  :res.status===403?'权限不足，或不能停用/取消当前登录账号的管理员权限'
  :res.status===503?'保存失败，请检查后端数据库连接状态'
  :'请求参数校验失败，请检查账号格式、密码长度（12–72 字节）及 GMT 角色配置'
 )
 return res.status===204?null:res.json()
}
function BrandMark(){
 return (
  <svg width="24" height="24" viewBox="0 0 32 32" fill="none" aria-hidden="true">
   <path d="M16 1 31 10 16 19 1 10Z" fill="#5eead4" />
   <path d="M1 14 14 22v9L1 23z" fill="#ecfffb" />
   <path d="M31 14 18 22v9l13-8z" fill="#14b8a6" />
  </svg>
 )
}
export function Gate({children}:{children:ReactNode}){
 const [ready,setReady]=useState(false)
 const [checking,setChecking]=useState(()=>!!sessionStorage.getItem('center'))
 const [submitting,setSubmitting]=useState(false)
 const [error,setError]=useState('')
 useEffect(()=>{
  if(!sessionStorage.getItem('center'))return
  api('me')
   .then(u=>{current=u;setReady(true)})
   .catch(()=>{sessionStorage.removeItem('center')})
   .finally(()=>setChecking(false))
 },[])
 if(ready)return children
 return (
  <main className="auth-page">
   <div className="auth-shell">
    <section className="auth-card" aria-label="管理员登录">
     {checking?(
      <div className="auth-checking">
       <Spin size="large" />
       <span>正在验证登录状态…</span>
      </div>
     ):(
      <>
       <div className="auth-brand">
        <div className="auth-logo"><BrandMark/></div>
        <div className="auth-title">
         <h1>GoTree · 项目中心</h1>
         <p>统一身份认证 · 管理员登录</p>
        </div>
       </div>
       {error&&<Alert type="error" showIcon title={error} className="auth-alert"/>}
       <Form
        className="auth-form"
        layout="vertical"
        requiredMark={false}
        onValuesChange={()=>{if(error)setError('')}}
        onFinish={async(v:{username:string;password:string})=>{
         setError('')
         setSubmitting(true)
         try{
          const r=await api('login',{username:v.username.trim(),password:v.password})
          sessionStorage.setItem('center',r.token)
          current=r.user
          setReady(true)
         }catch(e){
          setError(errMessage(e))
         }finally{
          setSubmitting(false)
         }
        }}
       >
        <Form.Item name="username" label="管理员账号" rules={[{required:true,whitespace:true,message:'请输入管理员账号'}]}>
         <Input size="large" autoFocus allowClear autoComplete="username" prefix={<UserOutlined/>} placeholder="请输入管理员账号"/>
        </Form.Item>
        <Form.Item name="password" label="密码" rules={[{required:true,message:'请输入密码'}]}>
         <Input.Password size="large" autoComplete="current-password" prefix={<LockOutlined/>} placeholder="请输入密码"/>
        </Form.Item>
        <Form.Item className="auth-submit-item">
         <Button block size="large" type="primary" loading={submitting} htmlType="submit" className="auth-submit">
          {submitting?'登录中…':'登录'}
         </Button>
        </Form.Item>
       </Form>
      </>
     )}
    </section>
    <p className="auth-foot">仅限授权管理员访问 · 如需开通或重置账号请联系系统管理员</p>
   </div>
  </main>
 )
}
export function allowed(kind:Destination['kind'],id:string){
 if(current.admin||kind==='custom')return true
 if(kind==='ops')return !!current.permissions?.length
 if(kind==='account')return current.pf?.includes(id)
 return current.operators?.includes(id)||current.approvers?.includes(id)
}
export async function launch(url:string,kind:Exclude<Destination['kind'],'custom'>,id:string){
 const target=window.open('about:blank','_blank')
 if(!target)return message.error('请允许打开新标签页')
 target.opener=null
 try{
  const dest=new URL(url)
  if(!['http:','https:'].includes(dest.protocol))throw Error('地址无效')
  const app=kind==='account'?'pf':kind
  const {code}=await api('ticket',{app,project:app==='ops'?'':id})
  dest.hash='sso='+code
  target.location.replace(dest.href)
 }catch(e){target.close();message.error(String(e))}
}
export function Controls({projects,online}:{projects:Project[];online:boolean}){
 const [drawerOpen,setDrawerOpen]=useState(false)
 const [users,setUsers]=useState<User[]>([])
 const [loadingUsers,setLoadingUsers]=useState(false)
 const [userQuery,setUserQuery]=useState('')
 const [editing,setEditing]=useState<User|null>()
 const [saving,setSaving]=useState(false)
 const [saveError,setSaveError]=useState('')
 const [form]=Form.useForm()
 const isAdmin=Form.useWatch('admin',form)
 const options=projects.filter(p=>p.category==='game').map(p=>({label:p.name+' · '+p.id,value:p.id}))

 async function loadUsers(){
  setLoadingUsers(true)
  try{
   setUsers(await api('users'))
  }catch(e){
   message.error(errMessage(e))
  }finally{
   setLoadingUsers(false)
  }
 }
 function openDrawer(){
  setDrawerOpen(true)
  setEditing(undefined)
  setUserQuery('')
  setSaveError('')
  void loadUsers()
 }
 function closeDrawer(){
  setDrawerOpen(false)
  setEditing(undefined)
  setSaveError('')
 }
 function selectUser(u:User|null){
  setSaveError('')
  setEditing(u)
 }
 useEffect(()=>{
  if(editing===undefined)return
  form.resetFields()
  if(editing){
   form.setFieldsValue({
    ...editing,
    password:'',
    pf:editing.pf||[],
    operators:editing.operators||[],
    approvers:editing.approvers||[],
    project_ids:editing.project_ids||[],
    permissions:editing.permissions||[]
   })
  }else{
   form.setFieldsValue({admin:false,disabled:false,password:'',pf:[],operators:[],approvers:[],project_ids:[],permissions:[]})
  }
 },[editing,form])
 async function save(v:User&{password?:string}){
  setSaveError('')
  const username=(v.username||'').trim()
  const password=v.password||''
  const pwdBytes=new TextEncoder().encode(password).length
  if((!editing||password.length>0)&&(pwdBytes<12||pwdBytes>72)){
   setSaveError(`密码长度需为 12–72 字节（当前 ${pwdBytes} 字节）`)
   return
  }
  const operators=v.operators||[]
  const approvers=v.approvers||[]
  const conflict=operators.filter(id=>approvers.includes(id))
  if(conflict.length){
   setSaveError(`同一项目不能同时设为 GMT 操作和 GMT 审批（冲突：${conflict.join('、')}）`)
   return
  }
  const payload={
   username,
   password,
   admin:!!v.admin,
   disabled:!!v.disabled,
   pf:v.pf||[],
   operators,
   approvers,
   project_ids:v.project_ids||[],
   permissions:v.permissions||[]
  }
  setSaving(true)
  try{
   await api(editing?'users/'+editing.username:'users',payload,editing?'PUT':'POST')
   if(username===current.username)return clear()
   message.success(editing?'已更新账号':'已创建账号')
   setEditing(undefined)
   await loadUsers()
  }catch(e){
   setSaveError(errMessage(e))
  }finally{
   setSaving(false)
  }
 }
 function logout(){
  api('logout',{}).then(clear).catch(()=>message.error('退出失败，请重试'))
 }

 const kw=userQuery.trim().toLowerCase()
 const filteredUsers=kw?users.filter(u=>u.username.toLowerCase().includes(kw)):users
 const roleLabel=current.admin?'超级管理员':'项目成员'
 const userMenu:MenuProps['items']=[
  {key:'info',disabled:true,label:<div className="nav-menu-user"><b>{current.username}</b><span>{roleLabel}</span></div>},
  {type:'divider'},
  {key:'logout',danger:true,icon:<LogoutOutlined/>,label:'退出登录',onClick:logout}
 ]
 const mobileMenu:MenuProps['items']=[
  {key:'status',disabled:true,label:<div className="nav-menu-status"><i className={online?'dot-on':'dot-off'}/><span>{online?'HTTP 平台已连接':'HTTP 平台未连接'}</span></div>},
  {key:'info',disabled:true,label:<div className="nav-menu-user"><b>{current.username}</b><span>{roleLabel}</span></div>},
  {type:'divider'},
  ...(current.admin?[{key:'users',icon:<TeamOutlined/>,label:'账号管理',onClick:openDrawer},{type:'divider' as const}]:[]),
  {key:'logout',danger:true,icon:<LogoutOutlined/>,label:'退出登录',onClick:logout}
 ]
 const inEditor=editing!==undefined

 return <nav className="nav-actions" aria-label="系统导航">
  <div className="nav-desktop">
   {current.admin&&<button type="button" className="nav-btn" onClick={openDrawer}><TeamOutlined/><span>账号管理</span></button>}
   <Dropdown trigger={['click']} placement="bottomRight" menu={{items:userMenu}}>
    <button type="button" className="nav-user" aria-label="账号菜单">
     <span className="nav-avatar" aria-hidden="true"><UserOutlined/></span>
     <span className="nav-username">{current.username}</span>
     <DownOutlined className="nav-caret"/>
    </button>
   </Dropdown>
  </div>
  <div className="nav-mobile">
   <Dropdown trigger={['click']} placement="bottomRight" menu={{items:mobileMenu}}>
    <button type="button" className="nav-menu-trigger" aria-label="打开导航菜单">
     <MenuOutlined/>
    </button>
   </Dropdown>
  </div>
  <Drawer
   open={drawerOpen}
   title={inEditor?(
    <div className="account-drawer-title">
     <Button type="text" size="small" icon={<ArrowLeftOutlined/>} aria-label="返回账号列表" onClick={()=>{setEditing(undefined);setSaveError('')}}/>
     <span>{editing?'编辑账号 · '+editing.username:'新建账号'}</span>
    </div>
   ):'账号管理'}
   size={520}
   styles={{wrapper:{maxWidth:'100vw'}}}
   onClose={closeDrawer}
   footer={inEditor?(
    <div className="footer">
     <Button onClick={()=>{setEditing(undefined);setSaveError('')}}>返回列表</Button>
     <Button type="primary" loading={saving} onClick={()=>form.submit()}>{editing?'保存修改':'创建账号'}</Button>
    </div>
   ):(
    <div className="footer">
     <Button onClick={closeDrawer}>关闭</Button>
     <Button type="primary" icon={<PlusOutlined/>} onClick={()=>selectUser(null)}>新建账号</Button>
    </div>
   )}
  >
   {!inEditor?(
    <div className="account-panel">
     <div className="account-toolbar">
      <Input
       allowClear
       prefix={<SearchOutlined/>}
       placeholder="搜索管理员账号"
       value={userQuery}
       onChange={e=>setUserQuery(e.target.value)}
      />
      <span className="account-count">共 {filteredUsers.length} 个账号</span>
     </div>
     {loadingUsers?(
      <div className="account-loading"><Spin/><span>加载账号列表…</span></div>
     ):!filteredUsers.length?(
      <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={kw?'没有匹配的账号':'暂无管理员账号'}/>
     ):(
      <div className="user-list">
       {filteredUsers.map(u=>{
        const pfCount=u.pf?.length||0
        const gmtCount=(u.operators?.length||0)+(u.approvers?.length||0)
        const opsCount=(u.project_ids?.length||0)+(u.permissions?.length||0)
        return (
         <div className="user-row" key={u.username}>
          <div className="user-row-info">
           <div className="user-row-avatar" aria-hidden="true"><UserOutlined/></div>
           <div className="user-row-text">
            <div className="user-row-main">
             <b>{u.username}</b>
             {u.username===current.username&&<Tag color="green">当前账号</Tag>}
             <Tag color={u.disabled?'default':u.admin?'cyan':'blue'}>{u.disabled?'已停用':u.admin?'超级管理员':'项目成员'}</Tag>
            </div>
            <div className="user-row-meta">
             {u.admin?'拥有全部项目与平台管理权限':`PF ${pfCount} 项 · GMT ${gmtCount} 项 · OPS ${opsCount} 项`}
            </div>
           </div>
          </div>
          <Button size="small" icon={<EditOutlined/>} onClick={()=>selectUser(u)}>编辑</Button>
         </div>
        )
       })}
      </div>
     )}
    </div>
   ):(
    <Form form={form} layout="vertical" className="editor account-form" onFinish={save} onValuesChange={()=>{if(saveError)setSaveError('')}}>
     {saveError&&<Alert type="error" showIcon title={saveError}/>}
     <section>
      <h3>基本信息</h3>
      <p>设置登录账号、密码及账号状态。</p>
      <div className="account-fields">
       <Form.Item name="username" label="账号" rules={[{required:true,pattern:/^[a-zA-Z0-9_.-]{3,64}$/,message:'请输入 3–64 位字母、数字、点、下划线或短横线'}]}>
        <Input disabled={!!editing} placeholder="3–64 位字母、数字、点、下划线或短横线"/>
       </Form.Item>
       <Form.Item
        name="password"
        label={'密码（12–72 字节'+(editing?'，留空保持原密码':'')+'）'}
        rules={[
         {required:!editing,message:'请输入密码'},
         {validator:(_,val)=>{
          if(!val)return Promise.resolve()
          const n=new TextEncoder().encode(String(val)).length
          return n>=12&&n<=72?Promise.resolve():Promise.reject(new Error(`密码需为 12–72 字节（当前 ${n} 字节）`))
         }}
        ]}
       >
        <Input.Password autoComplete="new-password" placeholder={editing?'留空则保持原密码不变':'请输入至少 12 位密码（12–72 字节）'}/>
       </Form.Item>
       <div className="account-switches">
        <div className="switch-card">
         <div>
          <b>超级管理员</b>
          <span>{editing?.username===current.username?'不能取消当前登录账号的管理员权限':'拥有所有项目与账号管理权限'}</span>
         </div>
         <Form.Item name="admin" valuePropName="checked" noStyle><Switch disabled={editing?.username===current.username}/></Form.Item>
        </div>
        <div className="switch-card">
         <div>
          <b>停用账号</b>
          <span>{editing?.username===current.username?'不能停用当前登录账号':'停用后该账号无法登录系统'}</span>
         </div>
         <Form.Item name="disabled" valuePropName="checked" noStyle><Switch disabled={editing?.username===current.username}/></Form.Item>
        </div>
       </div>
      </div>
     </section>
     <section>
      <h3>项目与平台权限</h3>
      <p>{isAdmin?'当前已开启超级管理员，默认拥有全部项目与平台权限；以下配置仅在普通成员角色时生效。':'为项目成员分配可访问的 PF 账号平台、GMT 操作及审批权限。'}</p>
      <div className="account-fields">
       {Object.entries({pf:'PF 账号平台',operators:'GMT 操作',approvers:'GMT 审批（同项目与操作互斥）'}).map(([name,label])=>(
        <Form.Item key={name} name={name} label={label}>
         <Select mode="multiple" placeholder="选择关联游戏项目" options={options}/>
        </Form.Item>
       ))}
      </div>
     </section>
     <section>
      <h3>OPS 运维权限</h3>
      <p>配置可访问的 OPS 项目范围与操作权限。</p>
      <div className="account-fields">
       <Form.Item name="project_ids" label="OPS 项目 ID（输入后回车）">
        <Select mode="tags" tokenSeparators={[',']} placeholder="输入项目 ID 后回车添加"/>
       </Form.Item>
       <Form.Item name="permissions" label="OPS 权限">
        <Select mode="multiple" optionFilterProp="label" placeholder="选择 OPS 权限项" options={permissions}/>
       </Form.Item>
      </div>
     </section>
    </Form>
   )}
  </Drawer>
 </nav>
}
