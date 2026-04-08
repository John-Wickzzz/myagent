```markdown
# 📋 MyAgent

MyAgent 是一个功能完善的智能助手系统，集成了大语言模型（Qwen）、工具调用框架（Eino）和前后端分离架构。系统支持：
- ✅ 智能对话：基于 Qwen 大模型的自然语言交互
- ✅ 工具调用：动态执行时间查询、知识库检索等技能
- ✅ 知识库检索：支持文档上传、向量化存储和语义检索（RAG）
- ✅ 会话管理：多会话支持、历史消息持久化
- ✅ 配置管理：多环境配置 + 环境变量覆盖，便于部署

## 🚀 快速开始

### 环境准备

#### 后端依赖

| 组件           | 版本要求 | 说明             |
| -------------- | -------- | ---------------- |
| Go             | ≥ 1.21   | 后端开发语言       |
| MySQL          | ≥ 8.0    | 业务数据持久化     |
| Redis          | ≥ 6.0    | 会话上下文缓存     |
| Docker (可选)  | ≥ 20.10  | 容器化部署         |

#### 前端依赖

| 组件         | 版本要求 | 说明        |
| ------------ | -------- | ----------- |
| Node.js      | ≥ 18.0   | 前端运行环境 |
| npm / pnpm   | ≥ 9.0    | 包管理工具    |

#### 云服务配置

| 服务     | 说明               | 获取方式         |
| -------- | ------------------ | ---------------- |
| Qwen API | 大模型 + Embedding  | 阿里云百炼控制台  |

### 安装步骤

1. 克隆项目  
   ```bash
   # TODO: 填写克隆命令
   ```  
2. 配置环境变量  
   复制环境变量模板并编辑：  
   ```bash
   # TODO: 复制 .env 模板并编辑
   ```  
   `.env` 示例：  
   ```bash
   QWEN_API_KEY=sk-xxxxxxxxxxxxxxxx
   QWEN_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
   QWEN_MODEL=qwen-plus
   QWEN_EMBEDDING_MODEL=text-embedding-v2

   # 数据库配置（开发环境）
   DB_HOST=localhost
   DB_PORT=3306
   DB_USER=agent_user
   DB_PASSWORD=agent123
   DB_NAME=agent_db

   # Redis 配置
   REDIS_ADDR=localhost:6379
   REDIS_PASSWORD=
   REDIS_DB=0

   #  应用配置
   APP_ENV=dev
   APP_PORT=8080
   ```  
3. 启动基础设施（Docker 方式）  
   ```bash
   # 启动 MySQL + Redis
   docker-compose up -d mysql redis
   # 验证服务
   docker-compose ps
   ```  
4. 初始化数据库  
   ```bash
   # TODO: 初始化数据库命令
   ```  
5. 启动后端服务  
   ```bash
   cd myagent

   # 安装依赖
   go mod tidy

   # 启动开发服务器
   go run cmd/server/main.go
   ```  
   ✅ 成功输出：  
   ✅ 配置加载成功 [env=dev]

   ✅ 数据库连接成功！

   ✅ Redis 连接成功！

   ✅ Agent 初始化成功！

   🚀 服务器启动成功！监听端口：8080 [env=dev]
6. 启动前端服务  
   ```bash
   cd frontend

   # 安装依赖
   npm install

   # 启动开发服务器
   npm run dev
   ```  
   ✅ 成功输出：  
   ```bash
     VITE v5.0.0  ready in 500 ms
   ➜  Local:   http://localhost:3000/
   ```  
7. 访问应用  
   打开浏览器访问：`http://localhost:3000`

## 📦 项目结构

```bash
myagent/
├── cmd/
│   └── server/
│       └── main.go              # 后端入口文件
├── configs/
│   └── application.yml          # 应用配置文件模板
├── internal/
│   ├── agent/                   # Agent 核心模块
│   │   ├── core/                # Agent 编排器
│   │   └── skills/              # 技能定义（时间/知识库）
│   ├── config/                  # 配置管理（Viper）
│   ├── handler/                 # HTTP 处理器（Gin）
│   ├── model/                   # 数据模型（GORM）
│   └── service/                 # 业务逻辑层
├── frontend/                    # 前端项目（Vue 3 + Vite）
│   ├── src/
│   │   ├── api/                 # API 封装
│   │   ├── components/          # Vue 组件
│   │   ├── views/               # 页面视图
│   │   └── main.ts              # 前端入口
│   ├── vite.config.ts           # Vite 配置（含代理）
│   └── package.json
├── scripts/
│   ├── init.sql                 # 数据库初始化脚本
│   └── init_test_knowledge.go   # 知识库测试数据脚本
├── docker/
│   ├── Dockerfile               # 后端 Dockerfile
│   └── docker-compose.yml       # 容器编排配置
├── .env.example                 # 环境变量模板
├── .gitignore                   # Git 忽略规则
├── go.mod                       # Go 依赖管理
└── README.md                    # 项目文档
```

## 🔧 核心模块说明

### 后端模块

| 模块       | 路径                  | 功能说明                         |
| ---------- | --------------------- | -------------------------------- |
| 配置管理    | `internal/config/`    | Viper + 环境变量，支持多环境配置  |
| Agent 核心  | `internal/agent/`     | Eino 框架集成，工具调用编排       |
| 技能系统    | `internal/agent/skills/` | 可扩展的工具定义（时间/知识库）   |
| 业务服务    | `internal/service/`   | 用户/会话/消息/知识库业务逻辑    |
| 数据模型    | `internal/model/`     | GORM 模型定义 + 自动迁移        |
| HTTP 接口   | `internal/handler/`   | Gin 路由 + 请求处理 + 错误处理    |

### 前端模块

| 模块       | 路径                 | 功能说明                               |
| ---------- | -------------------- | -------------------------------------- |
| API 封装    | `src/api/`          | Axios 封装 + 请求拦截 + 错误处理         |
| 核心组件    | `src/components/`   | ChatWindow/MessageItem/InputArea        |
| 页面视图    | `src/views/`        | 聊天主界面 + 登录注册页面             |
| 路由管理    | `src/router/`       | Vue Router + 权限守卫               |
| 状态管理    | `src/store/`        | Pinia 状态管理（可选扩展）            |

## 🧠 技能系统

| 技能       | 名称               | 触发条件             | 说明                        |
| ---------- | ------------------ | -------------------- | --------------------------- |
| 🔹 时间查询  | `get_current_time`  | 询问时间/日期/星期    | 返回当前准确时间 + 时区      |
| 🔹 知识库检索 | `search_knowledge` | 询问文档/技术细节/政策 | 向量相似度检索 + 结果整合     |

## 🧪 测试指南

### 后端测试

```bash
# TODO: 后端测试命令
```

### 前端测试

```bash
# TODO: 前端测试命令
```

### API 测试（Postman）

#### 快速测试接口

| 接口     | 方法 | 路径                          | 说明               |
| -------- | ---- | ----------------------------- | ------------------ |
| 健康检查  | GET  | `/health`                    | 服务状态            |
| 用户注册  | POST | `/api/register`              | 新用户注册          |
| 用户登录  | POST | `/api/login`                 | 登录并获取 Token    |
| 创建会话  | POST | `/api/sessions`             | 新建对话            |
| 发送消息  | POST | `/api/sessions/:id/messages` | 发送用户消息        |
| 获取历史  | GET  | `/api/sessions/:id/messages` | 查询消息记录        |



### 生产环境配置

- 设置 `APP_ENV=prod` 启用生产模式  
- 配置 HTTPS 反向代理（Nginx / Traefik）  
- 使用环境变量注入敏感配置（避免硬编码）  
- 启用日志轮转和监控告警  

## 🤝 贡献指南

欢迎提交 Issue 和 Pull Request！

### 提交流程

```bash
git checkout -b feat/your-feature
git commit -m "feat: add your feature"
git push origin feat/your-feature
```  

然后创建 Pull Request。

### 代码规范

- Go 代码：遵循 `gofmt` + `golangci-lint` 规范  
- Vue 代码：使用 ESLint + Prettier 格式化  
- 提交信息：遵循 Conventional Commits  

## 📄 许可证

本项目采用 Apache-2.0 License 开源协议。

## 🙏 致谢

- CloudWeGo Eino — Agent 开发框架  
- Qwen — 大语言模型服务  
- Vue 3 — 前端框架  
- Element Plus — UI 组件库  
```

**注意：** 请在所有包含 `# TODO` 注释的代码块中填入相应命令或示例内容，以完成配置和部署。
