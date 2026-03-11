# LightNote - 轻量笔记

基于 [需求文档](requirements/REQ-lightnote.md) 的轻量级笔记 Web 应用：Go 后端 + Vue3 前端，支持用户空间、笔记端到端加密与历史追溯（规划中）。

## 技术栈

- **后端**: Go 1.22+，SQLite，JWT 认证
- **前端**: Vue 3 + Vue Router，Vite

## 快速开始

### 1. 构建前端（首次或前端有改动时）

```bash
cd web && npm install && npm run build && cd ..
```

### 2. 启动后端（同时提供 API 与静态前端）

```bash
go run ./cmd/server
```

默认监听 `http://localhost:8080`。打开浏览器访问即可：注册/登录后进入个人空间。

### 开发时前后端分离

- 终端 1：`go run ./cmd/server`（仅 API，端口 8080）
- 终端 2：`cd web && npm run dev`（前端开发服务器，端口 5173，已配置代理到 8080）

访问 `http://localhost:5173` 使用前端开发服务器。

### 环境变量（可选）

| 变量 | 说明 | 默认值 |
|------|------|--------|
| HTTP_PORT | 服务端口 | 8080 |
| DB_PATH | SQLite 数据库路径 | data/lightnote.db |
| JWT_SECRET | JWT 签名密钥 | dev-secret-change-in-production |
| ALLOW_SIGNUP | 是否允许注册 | true |
| DATA_DIR | 数据目录 | data |

## 当前进度

- **Phase 1**：用户注册/登录、JWT、前端空间首页
- **Phase 2**：笔记 CRUD、AES-GCM 加密存储、登录返回 data_key、前端笔记列表与编辑
- **Phase 3**：每次保存生成时间点 key、历史表、历史列表/按 key 查看/回滚 API、前端历史面板与回滚
- **Phase 4**：Markdown 编辑/预览分栏（Typora 风格）、MD 渲染、Mermaid 流程图/思维导图、YAML frontmatter 解析与展示  
  - 预览中支持流程图：在正文使用 **\`\`\`mermaid** 或 **\`\`\`flowchart** 代码块，切换至「预览」或「分栏」即可看到渲染后的图表。
- **Phase 5**：图片上传 API（按用户存储）、粘贴/「插入图片」上传、预览鉴权加载；多文档标签栏与 Sublime 式切换
- **Phase 6**：公开笔记（发布后生成明文副本供未登录浏览）、`/u/:username` 公开列表与 `/public/note/:id` 单篇查看、Dockerfile + docker-compose 一键部署

## Docker 部署

```bash
docker compose up -d
```

访问 `http://localhost:8080`。数据持久化在 volume `lightnote_data`。

可选环境变量：`JWT_SECRET`、`ALLOW_SIGNUP`（见上表）。

## 项目结构

```
LightNote/
├── cmd/server/          # Go 服务入口
├── internal/
│   ├── auth/            # 认证（密码、JWT、密钥派生、注册/登录）
│   ├── config/          # 配置
│   ├── db/              # 数据库连接与迁移
│   ├── encrypt/         # AES-GCM 笔记加解密
│   ├── logger/          # 请求与业务日志
│   ├── attachment/      # 图片上传与鉴权查看
│   ├── note/            # 笔记 CRUD、历史版本、发布公开
│   └── public/          # 公开笔记列表与正文（无需登录）
├── web/                 # Vue3 前端
│   ├── src/
│   │   ├── api/         # 接口封装
│   │   ├── router/      # 路由
│   │   └── views/       # 页面
│   └── dist/            # 构建输出（由后端托管）
├── requirements/        # 需求文档
└── README.md
```
