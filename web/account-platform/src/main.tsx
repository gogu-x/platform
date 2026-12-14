import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { configure } from 'mobx'
import { App as AntApp, ConfigProvider, type ThemeConfig } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import App, { ProjectLoading, ProjectRequired } from './App'
import { platformApi } from './api/client'
import { ConsoleModel } from './store/model'
import './styles/console.css'
import './styles/panel.css'
import './styles/lists.css'

const theme: ThemeConfig = {
  token: {
    colorPrimary: '#0d8a7c',
    colorLink: '#0d8a7c',
    colorText: '#0f1f33',
    colorTextSecondary: '#5d6b7e',
    colorBgContainer: '#fff',
    colorBorder: '#dbe2ea',
    colorBorderSecondary: '#edf1f5',
    colorFillAlter: '#f8fafc',
    borderRadius: 10,
    controlHeight: 36,
    fontFamily: 'Inter, "Segoe UI", "PingFang SC", "Microsoft YaHei UI", "Microsoft YaHei", sans-serif',
  },
  components: {
    Button: { primaryShadow: '0 6px 16px -6px rgba(13,138,124,.55)', defaultShadow: 'none', fontWeight: 500 },
    Table: {
      headerColor: '#64748b',
      headerBg: '#f8fafc',
      headerSplitColor: 'transparent',
      rowHoverBg: '#f6fbfa',
      rowSelectedBg: '#ecf8f5',
      rowSelectedHoverBg: '#e3f4f0',
      cellPaddingBlock: 14,
      borderColor: '#eef2f6',
    },
    Segmented: { itemSelectedColor: '#0b7a6d', trackBg: '#eef2f6', trackPadding: 3, borderRadius: 10, borderRadiusSM: 8 },
  },
}

configure({ enforceActions: 'never' })
const root = createRoot(document.getElementById('root')!)

async function start() {
  const ids = new URLSearchParams(location.search).getAll('project')
  const id = ids[0]?.trim().toUpperCase()
  if (ids.length !== 1 || !/^[A-Z0-9][A-Z0-9_-]{0,23}$/.test(id)) {
    root.render(<ProjectRequired reason="missing" />)
    return
  }
  root.render(<ProjectLoading />)
  try {
    const project = await platformApi.snapshot(id)
    if (project.id !== id) throw new Error('项目不匹配')
    const model = new ConsoleModel(project)
    document.title = model.identity(project) + ' · 账号平台'
    root.render(
      <StrictMode>
        <ConfigProvider locale={zhCN} theme={theme} button={{ autoInsertSpace: false }}>
          <AntApp><App c={model} /></AntApp>
        </ConfigProvider>
      </StrictMode>,
    )
  } catch {
    root.render(<ProjectRequired reason="unavailable" />)
  }
}

void start()
