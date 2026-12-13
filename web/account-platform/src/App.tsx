import { useEffect, useState, type ReactNode } from 'react'
import { observer } from 'mobx-react-lite'
import { Alert, App as AntApp, Avatar, Button, Drawer, Dropdown, Tooltip } from 'antd'
import {
  ApiOutlined, CloudServerOutlined, DeploymentUnitOutlined, DownOutlined, FileTextOutlined, HistoryOutlined,
  KeyOutlined, MenuFoldOutlined, MenuOutlined, MenuUnfoldOutlined, PlusOutlined, ReloadOutlined, SafetyCertificateOutlined,
  SettingOutlined, TeamOutlined, UserAddOutlined,
} from '@ant-design/icons'
import type { ConsoleModel, Page } from './store/model'
import { Panel } from './components/Panel'
import { Lists } from './components/Lists'
import { ProjectAuthView, ChannelSettings, LoginSettings, AccessRules } from './components/Settings'

const ListView = observer(Lists)
type Props = { c: ConsoleModel }

const links: Record<Page, [string, ReactNode, string]> = {
  auth: ['接入鉴权', <ApiOutlined />, '配置当前项目的连接地址、服务端签名密钥与游戏服验票策略'],
  channels: ['渠道配置', <DeploymentUnitOutlined />, '为不同发行渠道独立配置版本号、CDN 地址与自定义参数'],
  login: ['登录方式', <KeyOutlined />, '配置玩家可用的登录渠道'],
  rules: ['准入规则', <SafetyCertificateOutlined />, '设置项目与区服的登录准入策略'],
  accounts: ['游戏账号', <TeamOutlined />, '在平台创建与管理游戏账号，批量配置白名单与登录限制'],
  events: ['登录日志', <HistoryOutlined />, '追踪每一次平台鉴权与进入游戏尝试'],
  log: ['操作日志', <FileTextOutlined />, '审计后台的所有变更操作'],
}

function Logo({ size = 28 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 32 32" fill="none" aria-hidden="true">
      <path d="M16 1 31 10 16 19 1 10Z" fill="#5eead4" />
      <path d="M1 14 14 22v9L1 23z" fill="#ecfffb" />
      <path d="M31 14 18 22v9l13-8z" fill="#14b8a6" />
    </svg>
  )
}

const Navigation = observer(function Navigation({ c }: Props) {
  return (
    <header className="masthead work-header">
      <div className="mast-inner">
        <div className="wordmark">
          <Logo size={24} />
          <span>GoTree</span>
        </div>
        <nav className="crumbs" aria-label="当前位置">
          <span>账号平台</span>
          <i>/</i>
          <span>{c.p.name}</span>
          <i>/</i>
          <b>{links[c.page][0]}</b>
        </nav>
        <div className="grow" />
        <span className="preview">
          <i />
          {c.onlineMode ? 'HTTP 平台已连接' : '本地离线模式'}
        </span>
        <Tooltip title="刷新数据">
          <button className="reset" aria-label="刷新数据" onClick={() => void c.syncFromServer()}>
            <ReloadOutlined />
          </button>
        </Tooltip>
        <Dropdown
          trigger={['click']}
          menu={{
            items: [
              { key: 'profile', label: c.onlineMode ? '管理员 · HTTP 在线' : '管理员 · 本地离线', disabled: true },
              { key: 'reset', label: '重置本地预览', icon: <ReloadOutlined />, onClick: () => c.open('重置演示') },
            ],
          }}
        >
          <button className="avatar" aria-label="预览菜单">
            <Avatar size={32}>GT</Avatar>
            <span className="who">
              <b>管理员</b>
              <small>{c.onlineMode ? 'HTTP 在线' : '本地离线'}</small>
            </span>
            <DownOutlined />
          </button>
        </Dropdown>
      </div>
    </header>
  )
})

function RailBrand() {
  return (
    <div className="rail-brand">
      <Logo />
      <span className="rail-label">
        <b>GoTree</b>
        <small>账号平台</small>
      </span>
    </div>
  )
}

const ProjectMenu = observer(function ProjectMenu({ c, onNavigate, collapsed = false }: Props & { onNavigate?: () => void; collapsed?: boolean }) {
  const groups: [string, Page[]][] = [
    ['项目配置', ['auth', 'channels', 'login', 'rules']],
    ['账号管理', ['accounts', 'events']],
    ['审计', ['log']],
  ]
  return (
    <div className="rail-content">
      <div className="rail-project">
        <small>当前项目</small>
        <div className="rail-identity" title={c.identity(c.p)}>
          <div className={'stamp stamp-' + c.p.color}>{c.p.id.slice(0, 3)}</div>
          <div className="rail-name">
            <b>{c.p.name}</b>
            <span className={'state-dot' + (c.p.enabled ? '' : ' disabled')}>{c.p.enabled ? '运行中' : '已停用'}</span>
          </div>
        </div>
      </div>
      <nav className="rail-nav" aria-label="账号平台功能">
        {groups.map(([section, pages]) => (
          <div key={section} className="rail-group">
            <small>{section}</small>
            {pages.map((key) => (
              <Tooltip key={key} title={collapsed ? links[key][0] : null} placement="right">
                <button
                  aria-label={links[key][0]}
                  aria-current={c.page === key ? 'page' : undefined}
                  onClick={() => {
                    c.go(key)
                    onNavigate?.()
                  }}
                >
                  {links[key][1]}
                  <span className="rail-label">{links[key][0]}</span>
                </button>
              </Tooltip>
            ))}
          </div>
        ))}
      </nav>
    </div>
  )
})

const Workspace = observer(function Workspace({ c, showMenu }: Props & { showMenu: () => void }) {
  const page = c.page
  return (
    <>
      {!c.p.enabled && <Alert type="warning" showIcon title="项目已停用，所有区服暂停登录。" />}
      <div className="page-title">
        <div className="work-heading">
          <Button className="menu-trigger" aria-label="功能菜单" icon={<MenuOutlined />} onClick={showMenu} />
          <div>
            <small>{c.identity(c.p)}</small>
            <h1>{links[page][0]}</h1>
            <p className="page-desc">{links[page][2]}</p>
          </div>
        </div>
        {page === 'auth' && (
          <Button type="primary" aria-label="编辑鉴权配置" icon={<SettingOutlined />} onClick={() => c.editAuth()}>
            编辑鉴权配置
          </Button>
        )}
        {page === 'channels' && (
          <Tooltip title={c.channelCreationHint}>
            <Button type="primary" aria-label="新增渠道" icon={<PlusOutlined />}
              disabled={!!c.channelCreationHint} onClick={() => c.editChannel()}>
              新增渠道
            </Button>
          </Tooltip>
        )}
        {page === 'accounts' && (
          <div className="page-actions">
            <Button onClick={() => c.go('rules')} icon={<SafetyCertificateOutlined />}>
              检查准入
            </Button>
            <Button type="primary" aria-label="创建账号" icon={<UserAddOutlined />} onClick={() => c.createAccount()}>
              创建账号
            </Button>
          </div>
        )}
      </div>
      {page === 'auth' ? (
        <ProjectAuthView c={c} />
      ) : page === 'channels' ? (
        <ChannelSettings c={c} />
      ) : page === 'login' ? (
        <LoginSettings c={c} />
      ) : page === 'rules' ? (
        <AccessRules c={c} />
      ) : (
        <ListView c={c} />
      )}
    </>
  )
})

const WorkspaceLayout = observer(function WorkspaceLayout({ c }: Props) {
  const [collapsed, setCollapsed] = useState(false)
  const [menuOpen, setMenuOpen] = useState(false)
  useEffect(() => {
    const media = window.matchMedia('(min-width: 1000px)')
    const onResize = () => {
      if (media.matches) setMenuOpen(false)
    }
    media.addEventListener('change', onResize)
    return () => media.removeEventListener('change', onResize)
  }, [])
  return (
    <div className={collapsed ? 'workspace-shell is-compact' : 'workspace-shell'}>
      <aside className="work-rail">
        <RailBrand />
        {!menuOpen && <ProjectMenu c={c} collapsed={collapsed} />}
        <button className="rail-fold" aria-label={collapsed ? '展开侧栏' : '收起侧栏'} onClick={() => setCollapsed(!collapsed)}>
          {collapsed ? <MenuUnfoldOutlined /> : <><MenuFoldOutlined />收起侧栏</>}
        </button>
      </aside>
      <main>
        <Navigation c={c} />
        <article>
          <Workspace c={c} showMenu={() => setMenuOpen(true)} />
        </article>
      </main>
      {menuOpen && (
        <Drawer open placement="left" size={266} title={<RailBrand />} rootClassName="rail-drawer" styles={{ body: { padding: 0 } }} onClose={() => setMenuOpen(false)}>
          <ProjectMenu c={c} onNavigate={() => setMenuOpen(false)} />
        </Drawer>
      )}
    </div>
  )
})

const App = observer(function App({ c }: Props) {
  const { message } = AntApp.useApp()
  useEffect(() => {
    if (c.notice) void message.open({ key: 'feedback', content: c.notice, type: 'info' })
  }, [message, c.notice])
  return (
    <>
      <WorkspaceLayout c={c} />
      {c.panel && <Panel c={c} />}
    </>
  )
})

export default App
