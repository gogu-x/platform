import {current,allowed,launch} from '../sso'
import type {CSSProperties} from 'react'
import {Button,Dropdown} from 'antd'
import {
  ArrowUpOutlined, BarChartOutlined, CloudServerOutlined, CodeOutlined, DatabaseOutlined,
  DeleteOutlined, DeploymentUnitOutlined, EditOutlined, LineChartOutlined, LinkOutlined,
  MoreOutlined, TeamOutlined, ToolOutlined
} from '@ant-design/icons'
import {destinations,type Project} from '../store/directory'

// Each project gets its own vector cover, independent of game art and remote assets.
const palettes = [
  ['#104046','#178080','#91f2ce'],['#292c59','#514a9a','#c0bafe'],
  ['#124264','#227eae','#9de6fa'],['#7e432e','#d0844e','#ffe5a3'],['#353e51','#66768b','#d9e4f2']
]
const toolPalettes = [
  ['#253761','#3965af','#acdafa'],['#56325e','#975a91','#f6cadf'],
  ['#214552','#367c96','#9ee6f7'],['#4a436c','#7667ae','#e0d7fd'],['#3b4d5f','#577c95','#c9f4ff']
]
const series=Array.from({length:12},(_,i)=>i)
function Illustration({project}:{project:Project}){
  const tone=project.color
  if(project.category==='ops'){
    return [<DatabaseOutlined/>,<ToolOutlined/>,<DeploymentUnitOutlined/>,<CloudServerOutlined/>,<CodeOutlined/>][tone]
  }
  if(project.category==='analysis')return tone===3?<BarChartOutlined/>:<LineChartOutlined/>
  if(project.category!=='game')return <LinkOutlined/>
  const ink=palettes[tone][2]
  return <svg className="contour" viewBox="158 0 114 114" aria-hidden="true"
    fill="none" stroke={ink} strokeWidth="1.5">
    {tone===0&&<>
      <circle cx="230" cy="34" r="21" fill={ink} fillOpacity=".65" stroke="none"/>
      {series.map(i=><path key={i} opacity={.85-i*.032} d={`M10 125 Q80 ${114-i} 121 ${72+3*i} T180 ${38+4*i} Q192 ${19+4.1*i} 213 ${55+3.9*i} T249 ${72+2.7*i} T310 ${20+3*i}`}/>)}
      {series.slice(0,9).map(i=><path key={i} opacity=".45" d={`M60 ${87+4*i} Q116 ${90+5*i} 148 ${45+4*i} T202 ${85+5*i} T315 ${61+3*i}`}/>)}
    </>}
    {tone===1&&<>
      <g transform="translate(210 62) rotate(-26)">
        {series.slice(0,12).map(i=><ellipse key={i} rx={48+i*9} ry={11+i*3.3} opacity={.95-i*.067}/>)}
        <circle r="27" fill="#4f4992" stroke={ink}/>
        {series.slice(0,13).map(i=><path key={i} d={`M${-Math.sqrt(729-(i-6)**2*16)} ${(i-6)*4} h${2*Math.sqrt(729-(i-6)**2*16)}`} opacity=".66"/>)}
        <circle cx="96" cy="12" r="4" fill={ink}/><circle cx="-66" cy="-21" r="2" fill={ink}/>
      </g>
      <path d="M261 16v13m-6-6.5h12 M122 22v9m-4.5-4.5h9" strokeWidth="1.6"/>
    </>}
    {tone===2&&<>
      {series.map(i=><path key={i} opacity={.3+i*.032} d={`M10 ${36+3*i} C102 ${100+4*i} ${135+3*i} ${-28+6*i} ${198+3*i} ${28+4*i} S280 ${116+4*i} 328 ${4+4*i}`}/>)}
      {series.slice(0,9).map(i=><path key={i} opacity=".48" d={`M20 ${82+i*4} Q110 ${138+i*4} 205 ${59+i*4} T315 ${40+i*4}`}/>)}
    </>}
    {tone===3&&<>
      <circle cx="219" cy="54" r="27" fill={ink} fillOpacity=".75" stroke="none"/>
      {series.map(i=><path key={i} opacity=".75" d={`M54 ${73+i*3} Q125 ${42+i*4} 191 ${74+i*4} T330 ${39+i*6}`}/>)}
      {series.map(i=><path key={i} d={`M219 16v-20`} transform={`rotate(${-91+i*10.5} 219 54)`} opacity=".48"/>)}
    </>}
    {tone===4&&<>
      {series.map(i=><circle key={i} cx={219+i*.6} cy={65+i*1.6} r={23+i*3.9} opacity={.8-i*.035}/>)}
      <path d="M76 104 336 34 M112 30 321 85" opacity=".65"/>
      <circle cx="262" cy="54" r="4" fill={ink}/><circle cx="166" cy="44" r="2" fill={ink}/>
    </>}
  </svg>
}

function projectStyle(p:Project){
  const [from,to]=(p.category==='game'?palettes:toolPalettes)[p.color]
  return {'--from':from,'--to':to} as CSSProperties
}


interface Props {
  project:Project
  compact:boolean
  category:string
  edit:()=>void
  remove:()=>void
}
export function ProjectEntry({project:p,compact,category,edit,remove}:Props){
  const links=destinations(p).filter(l=>allowed(l.kind,p.id))
  return <article className="entry" style={projectStyle(p)} data-project={p.id}>
    <div className="cover">
      <div className="thumb" aria-hidden="true"><Illustration project={p}/></div>
      <div className="name">
        <h3 title={p.name}>{p.name}</h3>
        <div className="meta"><code>{p.id}</code>{compact&&<span>{category}</span>}</div>
      </div>
      {current.admin&&<Dropdown trigger={['click']} placement="bottomRight" menu={{items:[
        {key:'edit',label:'编辑项目',icon:<EditOutlined/>,onClick:edit},
        {key:'remove',label:'移出项目中心',danger:true,icon:<DeleteOutlined/>,onClick:remove}
      ]}}>
        <Button className="more" type="text" icon={<MoreOutlined/>} aria-label={'管理 '+p.name}/>
      </Dropdown>}
    </div>
    <div className="launchers">
      {links.map(({label,url,kind},i)=>
        <a onClick={e=>{
          if(kind==='custom')return
          e.preventDefault()
          void launch(url,kind,p.id)
        }} key={i} title={url} href={url} target="_blank" rel="noopener noreferrer">
          {kind==='account'?<TeamOutlined/>:kind==='gmt'?<ToolOutlined/>:kind==='ops'?<CloudServerOutlined/>:<LinkOutlined/>}
          <span>{label}</span><ArrowUpOutlined className="jump"/>
        </a>)}
    </div>
  </article>
}
