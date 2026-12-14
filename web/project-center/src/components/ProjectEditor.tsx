import {useState} from 'react'
import {Alert, Button, Checkbox, Drawer, Input, Popconfirm, Select} from 'antd'
import {DeleteOutlined, EditOutlined, PlusOutlined, TeamOutlined, ToolOutlined} from '@ant-design/icons'
import {validate, type Category, type Directory, type Project, type Entry} from '../store/directory'

type Props={
  initial:Project
  editing:boolean
  directory:Directory
  onSave:(p:Project,categories:Category[])=>void
  onClose:()=>void
}
export function ProjectEditor({initial,editing,directory,onSave,onClose}:Props){
  const [draft,setDraft]=useState({...initial,links:initial.links??[]})
  const [error,setError]=useState('')
  const [categories,setCategories]=useState(directory.categories)
  const [typeName,setTypeName]=useState<string>()
  const [previousType,setPreviousType]=useState(initial.category)
  const customType=draft.category.startsWith('type-')
  const isGame=draft.category==='game'
  const patch=(changes:Partial<Project>)=>{
    setDraft({...draft,...changes})
    setError('')
  }
  function changeType(category:string){
    setTypeName(undefined)
    let links=draft.links
    if(category!=='game'&&!links.length)links=[{label:'',url:''}]
    if(category==='game')links=links.filter(item=>item.label||item.url)
    patch({category,links})
  }
  function addType(){
    setPreviousType(draft.category)
    changeType('new')
    setTypeName('')
  }
  function removeType(){
    setCategories(categories.filter(t=>t.id!==draft.category))
    changeType('other')
  }
  function changeLink(index:number,fields:Partial<Entry>){
    patch({links:draft.links.map((entry,i)=>index===i?{...entry,...fields}:entry)})
  }
  function save(){
    let nextCategories=categories
    let category=draft.category
    if(typeName!==undefined){
      const name=typeName.trim()
      if(!name)return setError('请填写类型名称')
      if(categories.some(t=>t.id!==category&&t.name.toLowerCase()===name.toLowerCase())){
        return setError('类型名称已存在，请从已有类型中选择')
      }
      if(category==='new'){
        category='type-'+Date.now()
        nextCategories=[...categories,{id:category,name}]
      }else{
        nextCategories=categories.map(t=>t.id===category?{...t,name}:t)
      }
    }
    const p={
      ...draft,category,id:draft.id.trim().toUpperCase(),name:draft.name.trim(),
      accountUrl:isGame?draft.accountUrl.trim():'',gmtUrl:isGame?draft.gmtUrl.trim():'',
      links:draft.links.map(({label,url,kind})=>({label:label.trim(),url:url.trim(),kind}))
    }
    const problem=validate(p)
    if(problem)return setError(problem)
    if(!editing&&directory.projects.some(item=>item.id===p.id))return setError('项目 ID 已存在，请换一个 ID')
    onSave(p,nextCategories)
  }
  return <Drawer open title={editing?'编辑项目':'新建项目'} size={500} styles={{wrapper:{maxWidth:'100vw'}}} onClose={onClose}
    footer={<div className="footer">
      <Button onClick={onClose}>取消</Button>
      <Button aria-label="保存项目" type="primary" onClick={save}>保存项目</Button>
    </div>}>
    <div className="editor">
      <div className="field">
        <label htmlFor="project-name">项目名称</label>
        <Input id="project-name" placeholder="项目名称" maxLength={32} value={draft.name}
          onChange={e=>patch({name:e.target.value})}/>
      </div>
      <div className="field">
        <label htmlFor="project-id">项目 ID</label>
        <Input id="project-id" placeholder="项目 ID" value={draft.id} maxLength={16} disabled={editing}
          onChange={e=>patch({id:e.target.value.toUpperCase()})}/>
      </div>
      <div className="field">
        <div className="type-label">
          <label htmlFor="category">项目类型</label>
          {typeName===undefined?
            <Button size="small" type="link" aria-label="新建类型" onClick={addType}>新建类型</Button>:
            <Button size="small" type="link" onClick={()=>changeType(draft.category==='new'?previousType:draft.category)}>选择已有类型</Button>}
        </div>
        {typeName!==undefined?
          <Input id="category" autoFocus placeholder="类型名称" maxLength={14} value={typeName}
            onChange={e=>{setTypeName(e.target.value);setError('')}}/>:
          <div className="type-picker">
            <Select id="category" value={draft.category} onChange={changeType}
              options={categories.map(t=>({value:t.id,label:t.name}))}/>
            {customType&&<>
              <Button aria-label="重命名类型" title="重命名类型" icon={<EditOutlined/>}
                onClick={()=>setTypeName(categories.find(t=>t.id===draft.category)!.name)}/>
              {!directory.projects.some(p=>p.category===draft.category)&&
                <Popconfirm title="删除此空类型？" description="保存项目时一并生效" onConfirm={removeType}>
                  <Button aria-label="删除类型" title="删除类型" icon={<DeleteOutlined/>}/>
                </Popconfirm>}
            </>}
          </div>}
      </div>
      <section>
        <h3>跳转入口</h3>
        {isGame?<div className="game-links">
          <p>留空使用部署时配置的后台地址。打开时自动带上项目 ID 和名称。</p>
          <div className="field">
            <label htmlFor="account-url"><TeamOutlined/> 账号平台</label>
            <Input id="account-url" placeholder="默认账号平台地址" value={draft.accountUrl}
              onChange={e=>patch({accountUrl:e.target.value})}/>
          </div>
          <div className="field">
            <label htmlFor="gmt-url"><ToolOutlined/> GMT</label>
            <Input id="gmt-url" placeholder="默认 GMT 地址" value={draft.gmtUrl}
              onChange={e=>patch({gmtUrl:e.target.value})}/>
          </div>
        </div>:<p>填写入口名称和完整网址，点击后在新标签页打开。</p>}
        {draft.links.map(({label,url,kind},index)=>
          <div className="custom-link" key={index}>
            <Input placeholder="入口名称" aria-label={'入口名称 '+(index+1)} maxLength={20} value={label}
              onChange={e=>changeLink(index,{label:e.target.value})}/>
            <Input placeholder="https://" aria-label={'入口地址 '+(index+1)} value={url}
              onChange={e=>changeLink(index,{url:e.target.value})}/>
            <Button type="text" icon={<DeleteOutlined/>} aria-label={'删除入口 '+(index+1)}
              disabled={!isGame&&draft.links.length===1}
              onClick={()=>patch({links:draft.links.filter((_,i)=>i!==index)})}/>
            <Checkbox checked={kind==='ops'} onChange={e=>changeLink(index,{kind:e.target.checked?'ops':undefined})}>
              使用 OPS 单点登录
            </Checkbox>
            {kind==='ops'&&<p>此地址将收到一次性登录票据，请确认它是可信的 OPS 前端地址。</p>}
          </div>)}
        <Button type="dashed" block aria-label="添加入口" icon={<PlusOutlined/>}
          onClick={()=>patch({links:[...draft.links,{label:'',url:''}]})}>添加入口</Button>
      </section>
      {error&&<Alert type="error" showIcon title={error}/>}
    </div>
  </Drawer>
}
