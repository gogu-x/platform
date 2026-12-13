# Platform 打包

每次构建生成三个独立镜像，一起归档为 `platform-<版本>.tar.gz`。前端由 Nginx 提供静态资源和 API 反向代理，Go 程序不内嵌页面。

| 镜像 | 构建来源 | 容器端口 |
| --- | --- | --- |
| xiaoguyun/platform-server | server/Dockerfile | 7000 |
| xiaoguyun/platform-account | web/Dockerfile，APP=account-platform | 80 |
| xiaoguyun/platform-center | web/Dockerfile，APP=project-center | 80 |

## Jenkins

1. 使用以本目录为根的 Git 仓库，包含 Jenkinsfile、server、web、两个 package-lock.json 和 Nginx 模板。不要提交 node_modules、dist 或本地密钥。
2. 新建流水线任务，选择 Pipeline script from SCM，配置 Git 地址、访问凭证和分支。脚本路径填 `Jenkinsfile`。构建节点需有 Git、Docker、gzip 和 POSIX shell。
3. BRANCH 留空时使用任务分支。ENV 选择 dev、beta 或 prod，控制 Vite mode 和镜像版本名。后端仍在启动时使用现有命令行配置。
4. ACCOUNT_URL 和 GMT_URL 是浏览器可访问的默认链接，包含协议，不填写时使用当前页面协议、主机和端口 5174、7100。可在项目中心按项目覆盖。HTTPS 部署建议填完整 HTTPS 地址。
5. 默认归档并推送，取消勾选 PUSH_IMAGE 时只归档。推送时使用 Jenkins 用户名密码凭证 dockerhub-xiaoguyun 发布三个版本标签和对应的分支-环境-latest 标签。版本为分支-环境-Git短哈希，不追加构建号。

## 部署

使用 `docker load -i platform-<版本>.tar.gz` 一次导入三个镜像。将三个容器加入同一个用户自定义 Docker 网络，先启动后端，网络别名设为 platform-server。传入 `--mongo-url`、`--mongo-username`、`--mongo-password` 和 `--jwt-secret`，使用部署环境的密钥管理功能，替换默认 JWT 密钥。后端健康检查路径为 /healthz。

两个前端都从同源 /api/ 访问服务。Nginx 启动时通过 PLATFORM_UPSTREAM 指定上游，默认 http://platform-server:7000，末尾不带斜杠。分别将账号平台和项目中心的 80 端口映射至 5174 和 5173，或使用各自的域名。GMT 仍由 gogs 独立打包。
