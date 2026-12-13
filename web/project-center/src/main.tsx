import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { App as AntApp, ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import App from './App'
import './styles/console.css'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <ConfigProvider
      locale={zhCN}
      theme={{
        token: {
          colorPrimary: '#0d8a7c',
          colorText: '#0f1f33',
          colorTextSecondary: '#5d6b7e',
          colorBorder: '#dbe2ea',
          colorBorderSecondary: '#e8edf3',
          borderRadius: 10,
          controlHeight: 38,
          fontFamily: 'Inter, "Segoe UI", "PingFang SC", "Microsoft YaHei UI", "Microsoft YaHei", sans-serif',
        },
        components: {
          Button: { primaryShadow: '0 6px 16px -6px rgba(13,138,124,.55)', defaultShadow: 'none', fontWeight: 500 },
          Drawer: { colorBgMask: 'rgba(8,18,32,.45)' },
        },
      }}
    >
      <AntApp>
        <App />
      </AntApp>
    </ConfigProvider>
  </StrictMode>,
)
