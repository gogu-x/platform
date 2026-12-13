import { useEffect, useState } from 'react'
import { Alert, App as AntApp, Button, Empty, Input } from 'antd'
import {
  AppstoreOutlined, BarChartOutlined, CloudServerOutlined, FolderOutlined, PlusOutlined,
  SearchOutlined, ThunderboltOutlined, UnorderedListOutlined,
} from '@ant-design/icons'
import { fetchDirectory, saveDirectory } from './api/client'
import { initial, loadDirectory, storageKey, type Category, type Directory, type Project } from './store/directory'
import { ProjectEntry } from './components/ProjectCenter'
import { ProjectEditor } from './components/ProjectEditor'

const icons: Record<string, React.ReactNode> = {
  game: <ThunderboltOutlined />,
  ops: <CloudServerOutlined />,
  analysis: <BarChartOutlined />,
}

function Header({ online }: { online: boolean }) {
  return (
    <header className="top-bar">
      <div className="mark">
        <svg width="30" height="30" viewBox="0 0 32 32" fill="none" aria-hidden="true">
          <path d="M16 1 31 10 16 19 1 10Z" fill="#5eead4" />
          <path d="M1 14 14 22v9L1 23z" fill="#ecfffb" />
          <path d="M31 14 18 22v9l13-8z" fill="#14b8a6" />
        </svg>
        GoTree
      </div>
      <strong>项目中心</strong>
      <span className="preview">{online ? 'HTTP 平台已连接' : '本地离线模式'}</span>
    </header>
  )
}

function mergeCategories(remote: Category[]): Category[] {
  const seen = new Set(remote.map((c) => c.id))
  const merged = [...remote]
  for (const base of initial.categories) {
    if (!seen.has(base.id)) {
      merged.push(base)
      seen.add(base.id)
    }
  }
  return merged
}

export default function App() {
  const { modal, message } = AntApp.useApp()
  const [loaded] = useState(loadDirectory)
  const [directory, setDirectory] = useState<Directory>(loaded.directory)
  const [warning, setWarning] = useState(loaded.warning)
  const [online, setOnline] = useState(false)
  const [query, setQuery] = useState('')
  const [compact, setCompact] = useState(false)
  const [editor, setEditor] = useState<{ draft: Project; editing: boolean }>()
  const [savedId, setSavedId] = useState('')

  useEffect(() => {
    void fetchDirectory().then((remote) => {
      if (remote && Array.isArray(remote.projects) && Array.isArray(remote.categories)) {
        setDirectory({
          categories: mergeCategories(remote.categories),
          projects: remote.projects,
        })
        setOnline(true)
      }
    })
  }, [])

  const { projects } = directory
  const categories = mergeCategories(directory.categories)
  const keyword = query.trim().toLowerCase()
  const visible = projects.filter((p) => p.id.toLowerCase().includes(keyword) || p.name.toLowerCase().includes(keyword))
  const knownIds = new Set(categories.map((c) => c.id))
  const extraCategories: Category[] = []
  for (const p of visible) {
    if (!knownIds.has(p.category)) {
      knownIds.add(p.category)
      extraCategories.push({ id: p.category, name: p.category })
    }
  }
  const groups = [...categories, ...extraCategories]
    .map((t) => ({ ...t, items: visible.filter((p) => p.category === t.id) }))
    .filter((t) => t.items.length > 0)

  useEffect(() => {
    if (!savedId) return
    document.querySelector('[data-project="' + savedId + '"]')?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
    setSavedId('')
  }, [savedId])

  function persist(next: Directory) {
    setDirectory(next)
    try {
      localStorage.setItem(storageKey, JSON.stringify(next))
      setWarning('')
    } catch {
      setWarning('浏览器无法保存本地缓存，已尝试同步至后端。')
    }
    void saveDirectory(next).then((ok) => {
      if (ok) setOnline(true)
    })
  }

  function create() {
    setEditor({
      editing: false,
      draft: { id: '', name: '', category: 'game', color: projects.length % 5, accountUrl: '', gmtUrl: '', links: [] },
    })
  }

  function save(p: Project, nextCategories: Category[]) {
    persist({
      categories: nextCategories,
      projects: editor?.editing ? projects.map((item) => (item.id === p.id ? p : item)) : [p, ...projects],
    })
    setQuery('')
    setEditor(undefined)
    setSavedId(p.id)
    message.success(editor?.editing ? '已更新项目' : '已添加项目')
  }

  function remove(p: Project) {
    modal.confirm({
      title: '将「' + p.name + '」移出项目中心？',
      content: '仅从项目目录移除，不会删除对应项目在平台隔离库中的数据。',
      okText: '移出',
      okButtonProps: { danger: true },
      onOk: () => persist({ ...directory, projects: projects.filter((item) => item.id !== p.id) }),
    })
  }

  function card(p: Project) {
    return (
      <ProjectEntry
        key={p.id}
        project={p}
        compact={compact}
        category={categories.find((t) => t.id === p.category)?.name || p.category}
        edit={() => setEditor({ draft: p, editing: true })}
        remove={() => remove(p)}
      />
    )
  }

  return (
    <>
      <Header online={online} />
      <main>
        <div className="toolbar">
          <div className="view-title">
            <b>{compact ? '项目列表' : '按类型浏览'}</b>
            <span>{keyword ? '找到 ' + visible.length + ' 个匹配项目' : '共 ' + visible.length + ' 个项目'}</span>
          </div>
          <div className="tools">
            <Input
              allowClear
              prefix={<SearchOutlined />}
              placeholder="搜索项目名称或 ID"
              value={query}
              aria-label="搜索项目名称或 ID"
              onChange={(e) => setQuery(e.target.value)}
            />
            <div className="mode">
              <button type="button" aria-label="卡片视图" title="卡片视图" aria-pressed={!compact} onClick={() => setCompact(false)}>
                <AppstoreOutlined />
              </button>
              <button type="button" aria-label="列表视图" title="列表视图" aria-pressed={compact} onClick={() => setCompact(true)}>
                <UnorderedListOutlined />
              </button>
            </div>
          </div>
          <Button type="primary" aria-label="新建项目" icon={<PlusOutlined />} onClick={create}>
            新建项目
          </Button>
        </div>
        {warning && <Alert type="warning" title={warning} showIcon />}
        {!visible.length ? (
          <Empty description={keyword ? '没有匹配的项目' : '暂无项目'}>
            {keyword && <Button onClick={() => setQuery('')}>清空搜索</Button>}
          </Empty>
        ) : compact ? (
          <section className="list" aria-label="项目列表">
            {visible.map(card)}
          </section>
        ) : (
          <div className="board" role="region" aria-label="按类型查看项目">
            {groups.map((t) => (
              <section className="lane" key={t.id} data-category={t.id} aria-label={t.name}>
                <h2>
                  <i className="lane-icon">{icons[t.id] || <FolderOutlined />}</i>
                  <span title={t.name}>{t.name}</span>
                  <small>{t.items.length}</small>
                </h2>
                <div className="cards">{t.items.map(card)}</div>
              </section>
            ))}
          </div>
        )}
      </main>
      {editor && (
        <ProjectEditor directory={directory} editing={editor.editing} initial={editor.draft} onSave={save} onClose={() => setEditor(undefined)} />
      )}
    </>
  )
}
