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

项目中心从后端加载目录。账号平台只允许进入项目中心已登记的游戏项目。无项目或服务不可用时不会展示模拟数据。

## 项目中心统一登录

管理员由 platform-server 独立保存在 `platform_directory.administrators`。首次启动通过 `--admin-username`（默认 `admin`）和 `--admin-password`（12–72 字节）设置管理员。命令行密码可被本机进程查看，部署环境可用 `CENTER_BOOTSTRAP_PASSWORD` 提供密码。创建成功后可移除初始参数。已有管理员时不会重置密码。

管理员可以创建账号、重置密码、分配权限及停用账号。旧 OPS 用户和令牌不参与认证。游戏玩家账号仍由 PF 管理。

- OPS 后端将 `CENTER_URL` 设为项目中心实际使用的 platform-server 地址，例如 `http://platform-server:7000`，不附加 API 路径。启用定时开服时，两个后端均须配置相同的 `CENTER_OPS_SERVICE_KEY`（至少 32 字节）。已有任务需使用新账号重新授权。OPS 项目 ID 使用 OPS 自身项目编号。
- GMT 复用各项目 YAML 的 `platform.http_url` 和 `platform.project_id`。超级管理员默认可操作所有项目，指定为某项目审批员后只可审批该项目，不能审批自己提交的任务。
- 公网入口使用 HTTPS。PF、GMT 使用目录中对应游戏的站点地址。只配置可信的站点。
- 登录会话为 8 小时，跳转票据 30 秒内仅能兑换一次，按系统和项目隔离。项目中心退出会撤销本次登录派生的全部会话。修改账号会撤销该账号所有会话。当前使用单实例内存会话，重启后重新登录。项目中心不可用时业务后台拒绝授权。

### 配置 OPS 入口

1. 更新 platform-server、项目中心前端和 OPS 前后端。由管理员在项目中心打开「编辑项目 → 跳转入口」，填写浏览器可访问的 OPS 前端完整网址，勾选「使用 OPS 单点登录」并保存。已有 OPS 外链也需勾选一次。普通链接无论名称和分类如何都不会收到票据。
2. 在「账号管理」中为普通成员分配 OPS 权限和所需项目范围。超级管理员默认可用。打开入口时，项目中心签发 `app=ops`、`project=""` 的一次性票据，OPS 兑换后按账号权限展示页面。目录卡片 ID 不参与 OPS 授权。
3. 项目中心反向代理应保留浏览器的 `Origin` 请求头。成功兑换后，OPS 在当前标签页记住签票页面的源，供退出时返回。直接访问 OPS 或缺少有效来源时，请从原项目中心标签页进入。更换 OPS 域名只需编辑入口地址。
