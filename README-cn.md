# Kumo-Admin

<div align="center">
  <img src="assets/logo.png" width="180" height="180" />
  <p><strong>Kumo 内部管理平台</strong></p>
</div>

Kumo-Admin 是 Kumo 内部使用的后台管理系统，主要用于 Kumo 内部业务系统的管理、配置和运维。

本项目采用前后端分离架构，后端基于 Go，前端基于 Vue，提供统一的管理界面和后台服务基础能力，并根据 Kumo 内部业务需求持续定制和演进。

## 1. 项目声明

### 1.1 项目来源

Kumo-Admin 基于 [Gin-Vue-Admin](https://github.com/flipped-aurora/gin-vue-admin) 项目进行二次开发。

Gin-Vue-Admin 的原始代码、相关知识产权及其原有成果归属于相应权利人。Kumo 不主张拥有 Gin-Vue-Admin 原项目的作者身份或原始著作权。

Kumo-Admin 是 Kumo 根据内部业务需求进行修改、扩展和维护的内部项目，不代表 Gin-Vue-Admin 官方项目，也不代表其作者或维护团队。

### 1.2 使用范围

本项目定位为 Kumo 内部使用的项目，未经 Kumo 明确许可，不得擅自将本项目代码、构建产物或相关内部资料用于对外发布、传播、转售、再分发或其他非授权用途。

本项目不构成对 Gin-Vue-Admin 原项目或其相关代码的独立授权、转授权或再许可。

如需使用 Gin-Vue-Admin 原项目，请通过其官方渠道了解项目及其适用的授权条件：

https://github.com/flipped-aurora/gin-vue-admin

### 1.3 权利与责任说明

1. 本项目尊重 Gin-Vue-Admin 原项目及其他第三方的知识产权。涉及第三方代码、组件、依赖和相关成果的权利归属，按照各自适用的许可证及授权约定处理。
2. Kumo 仅对自身开发、修改和维护的内容主张相应权利，不主张对上游项目或第三方成果拥有原始著作权。
3. 任何个人或组织未经授权获取、复制、传播、使用或分发本项目的，应自行确认其行为的合法性，并依法承担由其行为产生的相应责任。
4. 对于第三方擅自获取、使用、传播或分发本项目所引发的版权及其他权利纠纷，Kumo 不为第三方未经授权的行为承担责任；法律另有规定或 Kumo 自身依法应承担责任的情形除外。
5. 使用者不得将本项目或其衍生内容冒充 Gin-Vue-Admin 官方项目，也不得冒称为 Gin-Vue-Admin 原作者或权利人。

## 2. 技术架构

Kumo-Admin 采用前后端分离架构。

| 部分 | 技术 |
|---|---|
| 后端语言 | Go |
| Web 框架 | Gin |
| ORM | GORM |
| 前端框架 | Vue 3 |
| UI 组件库 | Element Plus |
| 前端构建工具 | Vite |
| 数据库 | MySQL / MariaDB |
| 缓存 | Redis |
| 配置管理 | Viper |
| 日志 | Zap |
| API 文档 | Swagger |

具体依赖版本以项目中的 `go.mod`、`package.json` 和锁定文件为准。

## 3. 项目结构

```text
Kumo-Admin/
├── server/                 # 后端服务
│   ├── api/                # API 接口
│   ├── initialize/         # 初始化逻辑
│   ├── middleware/         # 中间件
│   ├── model/              # 数据模型
│   ├── router/             # 路由
│   ├── service/            # 业务服务
│   ├── config/             # 配置定义
│   ├── utils/              # 工具代码
│   └── ...
├── web/                    # Web 前端
│   ├── src/
│   │   ├── api/            # API 请求
│   │   ├── components/     # 公共组件
│   │   ├── core/           # 核心配置
│   │   ├── router/         # 路由
│   │   ├── view/           # 页面
│   │   └── ...
│   ├── public/             # 静态资源
│   └── ...
├── assets/                 # 项目资源
└── README.md
```

目录以实际代码为准，后续会根据 Kumo-Admin 的开发需要持续调整。

## 4. 环境要求

### 后端

- Go：版本以 `server/go.mod` 中的要求为准。
- 数据库：MySQL 或 MariaDB。
- Redis：根据项目配置启用。
- 开发工具：GoLand 或 Visual Studio Code。

### 前端

- Node.js：建议使用 Node.js 18.16.0 或更高版本。
- npm：使用项目对应的依赖锁定文件安装依赖。
- 开发工具：Visual Studio Code 或其他支持 Vue 的 IDE。

## 5. 开发与运行

### 5.1 后端服务

进入后端目录：

```bash
cd server
```

安装或整理 Go 依赖：

```bash
go mod tidy
```

执行项目代码生成：

```bash
go generate ./...
```

启动后端服务：

```bash
go run .
```

后端服务的监听地址、端口、数据库连接和 Redis 配置，以项目配置文件为准。

### 5.2 Web 前端

进入前端目录：

```bash
cd web
```

安装依赖：

```bash
npm install
```

查看项目可用命令：

```bash
npm run
```

根据 `package.json` 中定义的脚本启动开发服务，例如：

```bash
npm run dev
```

构建生产版本：

```bash
npm run build
```

前端开发服务器的端口、API 代理和构建输出目录，以 Vite 配置为准。

### 5.3 前后端联调

开发期间分别启动后端服务和前端开发服务。

前端通过 API 配置访问后端接口。跨域、代理目标、接口前缀等参数应与后端服务配置保持一致。

建议优先验证以下流程：

1. 用户登录及身份认证。
2. 用户信息和菜单加载。
3. 动态路由生成。
4. 用户、角色和菜单管理。
5. API 权限验证。
6. 文件上传与下载。
7. 数据库及缓存相关功能。

## 6. API 文档

项目使用 Swagger 维护 API 文档。

安装 Swagger 工具：

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

进入后端目录：

```bash
cd server
```

生成 API 文档：

```bash
swag init
```

启动后端服务后，根据实际服务地址访问：

```text
http://localhost:8888/swagger/index.html
```

如果服务端口或 Swagger 路由发生变化，以实际配置为准。

## 7. 功能模块

项目基于现有管理平台基础能力，并根据 Kumo 内部业务需求进行修改和扩展。

现有基础功能包括：

- 用户管理：用户信息及账号管理。
- 角色管理：角色创建和角色权限分配。
- 菜单管理：菜单配置和动态路由。
- 权限管理：基于身份认证和访问策略的接口权限控制。
- API 管理：接口信息及权限关联。
- 系统配置：后台运行参数管理。
- 文件管理：文件上传、下载及相关存储能力。
- 日志管理：系统运行及操作日志。
- 代码生成：根据数据模型生成基础业务代码。

具体功能以当前代码实现为准。

## 8. 内部开发约定

1. 本项目以 Kumo 内部业务需求为开发依据。
2. 项目代码、模块结构和依赖可以根据实际需要进行调整，不以兼容上游项目为目标。
3. 新增功能应优先考虑模块边界、接口一致性和可维护性。
4. 修改公共接口时，应同步检查前后端调用关系。
5. 变更数据库模型时，应同步考虑迁移、数据兼容和已有业务。
6. 引入第三方依赖时，应检查其许可证、维护状态和安全风险。
7. 对外发布或共享项目内容前，应经过 Kumo 内部授权和审查。

---

**Kumo-Admin**

Kumo 内部项目，仅供授权范围内使用。
