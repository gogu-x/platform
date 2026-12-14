import assert from 'node:assert/strict'
import test from 'node:test'
import { createServer } from 'vite'

test('only explicit OPS entries request project-independent tickets', async t => {
  const vite = await createServer({
    configFile: false,
    server: { middlewareMode: true, hmr: false, watch: null },
    optimizeDeps: { noDiscovery: true },
  })
  t.after(() => vite.close())
  const { destinations } = await vite.ssrLoadModule('/src/store/directory.ts')
  const { launch } = await vite.ssrLoadModule('/src/sso.tsx')
  const requests = []
  const opened = []
  globalThis.window = {
    location: { href: 'https://center.example/' },
    open: () => ({ location: { replace: url => opened.push(new URL(url)) } }),
  }
  globalThis.sessionStorage = { getItem: () => 'test-session' }
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    assert.equal(url, '/api/v1/sso/ticket')
    assert.equal(options.headers.Authorization, 'Bearer test-session')
    requests.push(JSON.parse(options.body))
    return Response.json({ code: 'test-ticket' })
  })
  const project = {
    id: 'G1', name: '游戏', category: 'game',
    links: [
      { label: 'OPS', url: 'https://ordinary.example/' },
      { kind: 'ops', label: '运维', url: 'https://ops.example/hosts?tab=active' },
    ],
  }
  const links = destinations(project)
  assert.deepEqual(links.map(l => l.kind), ['account', 'gmt', 'custom', 'ops'])
  assert.deepEqual(destinations({ ...project, category: 'ops' }).map(l => l.kind), ['custom', 'ops'])
  for (const link of links) {
    if (link.kind !== 'custom') await launch(link.url, link.kind, project.id)
  }
  assert.deepEqual(requests, [
    { app: 'pf', project: 'G1' },
    { app: 'gmt', project: 'G1' },
    { app: 'ops', project: '' },
  ])
  assert.equal(opened.length, 3)
  assert.equal(opened[2].href, 'https://ops.example/hosts?tab=active#sso=test-ticket')
})
