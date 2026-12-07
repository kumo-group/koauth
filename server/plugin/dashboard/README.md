# KMA 数据看板插件（`dashboard`）

## 1. 插件简介

`dashboard` 是基于已发布 Dataset 版本的可视化数据看板插件，提供看板列表、面板编排、全局变量、图表渲染、对象授权和受限执行能力。

主要能力：

- 看板列表分页展示全部内容，查看和编辑进入独立详情路由
- 数据表、指标卡、折线图、面积图、柱状图、饼图、环形图和散点图
- Dataset 明细/聚合查询、过滤、排序、维度、指标和聚合配置
- 全局变量绑定一个或多个 Dataset 参数
- 24 列网格布局，支持拖拽、缩放、保存和取消
- 系列颜色、表格列固定位置、最小/最大宽度和横向滚动
- 自动刷新、整板刷新、单图刷新和只读查看模式
- 角色级查看、编辑、管理授权，以及 Dataset 描述/执行权限联动
- 单板面板数、并发、超时、行数和单用户执行限制

插件基于标准 `plugin/v2` 体系实现，并依赖 `dataset` 插件提供查询契约和数据权限。

## 2. 启用方式

本仓库默认已接入。其他项目可在 `server/plugin/register.go` 中空导入：

```go
import (
    _ "github.com/kumo-group/koauth/plugin/dashboard"
)
```

启动时自动迁移表结构、播种「看板」菜单/按钮/API 权限、为管理员角色 `888` 补齐授权，并启动配置热更新。

私有路由使用 `JWTAuth → MustChangePwdGuard → CasbinHandler → DataScope` 中间件链。

## 3. 数据表

| 表名 | 用途 |
| --- | --- |
| `kma_dashboards` | 看板基本信息、状态、刷新周期、布局和乐观锁版本 |
| `kma_dashboard_panels` | 面板数据集查询、图表配置和网格布局 |
| `kma_dashboard_variables` | 全局变量及 Dataset 参数绑定 |
| `kma_dashboard_grants` | 角色级对象授权 |
| `kma_dashboard_configs` | 单行运行限制和版本号 |

## 4. 配置说明

### 4.1 看板与面板

页面：`web/src/plugin/dashboard/view/index.vue`；面板编辑器：`components/panelEditor.vue`。

看板设置包括名称、Code、描述、状态、自动刷新、变量和角色授权。面板设置包括 Dataset、锁定版本、明细/聚合查询、字段、过滤、排序、图表类型、分类/数值/系列字段、颜色和表格列配置。

支持的图表类型：`table`、`stat`、`line`、`area`、`bar`、`pie`、`donut`、`scatter`。

### 4.2 运行限制默认值

| 字段 | 默认值 | 作用 |
| --- | ---: | --- |
| `maxPanels` | 30 | 单看板最大面板数 |
| `maxVariables` | 20 | 单看板最大变量数 |
| `maxGrants` | 100 | 单看板最大授权角色数 |
| `minRefreshInterval` | 15 | 自动刷新最短秒数 |
| `dashboardTimeout` | 60 | 看板、单图和预览超时秒数 |
| `maxPanelConcurrency` | 6 | 单看板面板并发数 |
| `maxConcurrentQueries` | 32 | 实例 Dataset 查询并发数 |
| `maxConcurrentRunsPerUser` | 2 | 单用户执行并发数 |
| `maxPanelResultRows` | 2000 | 单面板最大返回行数 |

页面：`web/src/plugin/dashboard/view/config.vue`。保存后当前实例立即生效，其他实例按版本轮询同步。

## 5. 接口清单

以下路径省略系统前缀 `RouterPrefix`。

- `POST /dashboard/createDashboard`：创建看板
- `PUT /dashboard/updateDashboard`：更新看板、变量、面板和授权
- `DELETE /dashboard/deleteDashboard`：删除看板
- `GET /dashboard/getDashboardList`：分页获取看板列表
- `GET /dashboard/findDashboard`：获取看板详情
- `POST /dashboard/runDashboard`：执行整板
- `POST /dashboard/runPanel`：执行单图
- `POST /dashboard/previewPanel`：预览面板配置
- `GET /dashboard/getDashboardConfig`：获取运行限制
- `PUT /dashboard/updateDashboardConfig`：更新运行限制

## 6. 核心业务流程

1. 新建看板，填写名称、Code 和描述。
2. 添加全局变量并绑定 Dataset 参数。
3. 添加面板，先读取 Dataset 契约，再配置查询和图表映射。
4. 保存看板；系统会校验 Dataset 已发布、参数绑定、图表字段和布局限制。
5. 查看模式执行查询和刷新，但不允许修改配置。
6. 编辑模式可调整面板、变量、颜色、列宽和布局，保存时使用乐观锁版本防止覆盖。

面板执行链路为：看板授权 → Dataset 授权 → DataScope → 参数合并 → 受限查询 → 图表渲染/错误脱敏 → 结构化日志。

## 7. 前端接入说明

插件前端目录：`web/src/plugin/dashboard`。

- `view/index.vue`：列表、查看、编辑和看板运行页
- `view/config.vue`：运行限制配置
- `components/panelEditor.vue`：面板编辑器
- `components/chartRenderer.vue`：图表和表格渲染
- `api/dashboard.js`：请求封装
- `utils/dashboard.js`、`utils/dashboard-view.js`：图表选项和详情路由工具

静态路由：`dashboardCenter/visualDashboard/:id/view` 和 `dashboardCenter/visualDashboard/:id/edit`。

## 8. 目录结构

```text
server/plugin/dashboard/
├── api/ initialize/ model/ router/ service/ config/ gen/
├── plugin/ plugin.go

web/src/plugin/dashboard/
├── api/ components/ utils/ view/
```

## 9. 常见问题

- **列表有看板但无法查看**：检查角色菜单/API 权限和看板 `canView` 授权。
- **面板保存失败**：确认 Dataset 已发布、字段仍存在、参数类型一致，且没有超过运行限制。
- **图表无数据**：先在 Dataset 中测试同一版本，再检查变量默认值和 DataScope 范围。
- **编辑后跳到查看**：查看和编辑是不同静态路由，确认操作按钮使用 `/:id/edit`。
- **布局保存冲突**：当前版本已被其他管理员更新，重新加载后再保存。
