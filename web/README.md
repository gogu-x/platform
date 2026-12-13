# GoTree 规范化前端工程

以下三个项目均使用 **Vite + React + TypeScript + Ant Design**，通过 HTTP/JSON 访问后端。

| 前端项目 | 默认开发端口 | 对接后端服务 | 代理目标 |
| --- | --- | --- | --- |
| `project-center` | `5173` | `platform`（项目目录 API） | `http://127.0.0.1:7000` |
| `account-platform` | `5174` | `platform`（每项目隔离 Actor + 独立 MongoDB 库） | `http://127.0.0.1:7000` |
| `../../gogs/gmt/web` | `7100`（热更新 `5175`） | [独立 GMT](../../gogs/gmt/README.md) | `http://127.0.0.1:7100` |

## 启动与构建

按表中相对于 platform/web 的路径进入对应工程目录。项目中心和账号平台分别构建部署，Go 后端位于 platform/server，不嵌入前端资源。

```bash
npm install
npm run dev    # 本地开发（内置 /api 代理）
npm run build  # TypeScript 严格检查 + Vite 生产打包输出至 dist/
```

后端未启动时，前端会自动降级为本地离线预览模式；后端启动后刷新即可自动切换为实时 HTTP 数据。
