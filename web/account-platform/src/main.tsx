import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { configure } from 'mobx'
import { App as AntApp, ConfigProvider, type ThemeConfig } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import App from './App'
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
const model = new ConsoleModel()
document.title = model.identity(model.p) + ' · 账号平台'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ConfigProvider locale={zhCN} theme={theme} button={{ autoInsertSpace: false }}>
      <AntApp>
        <App c={model} />
      </AntApp>
    </ConfigProvider>
  </StrictMode>,
)
