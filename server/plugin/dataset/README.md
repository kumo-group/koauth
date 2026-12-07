# KMA 数据集插件（`dataset`）

## 1. 插件简介

`dataset` 是 kumo-admin 的统一数据查询与语义建模插件。它把数据库表或只读 SQL 封装成可发布、可授权、可审计的数据集契约，为看板和报表提供稳定的数据来源。

主要能力：

- 双数据源模式：支持数据表模式和只读 SQL 模式
- 多连接发现：可读取主库及已经初始化的 GORM 连接别名
- 可视化字段建模：配置字段显示名、数据类型、维度/指标角色、默认聚合、过滤和排序能力
- 表关联：数据表模式支持受控的多表关联配置
- 动态参数：支持必填参数、默认值、字段映射和过滤运算符
- 草稿与发布：编辑草稿不会影响已发布版本，发布后供看板、报表等下游能力使用
- 明细与聚合查询：统一支持字段选择、过滤、排序、分页、维度和指标聚合
- 查询保护：只读 SQL 校验、查询超时、最大行数、缓存和并发控制
- 对象授权：按角色区分描述、执行和管理权限
- 审计日志：记录调用人、角色、数据集、耗时、结果行数、缓存命中和失败原因

插件基于标准 `plugin/v2` 体系实现。

## 2. 启用方式

本仓库默认已接入该插件。

如果在其他项目手动接入，请在 `server/plugin/register.go` 中空导入：

```go
import (
    _ "github.com/kumo-group/koauth/plugin/dataset"
)
```

空导入会触发插件的 `init()` 自注册，系统启动后自动完成：

- 迁移并校验数据集相关表结构
- 播种「数据集」菜单、隐藏编辑路由和 API 权限点
- 注册私有路由
- 为默认管理员角色 `888` 补齐菜单授权

所有数据集接口均为私有接口，使用系统统一的 `JWTAuth → MustChangePwdGuard → CasbinHandler → DataScope` 中间件链。

## 3. 数据表

| 表名 | 用途 |
| --- | --- |
| `kma_datasets` | 数据集主记录、状态、草稿版本和当前发布版本指针 |
| `kma_dataset_revisions` | 草稿与历史版本的数据源、缓存、超时和最大行数配置 |
| `kma_dataset_fields` | 版本字段契约、语义角色和可查询能力 |
| `kma_dataset_joins` | 数据表模式的关联关系 |
| `kma_dataset_parameters` | 数据集运行参数及其字段映射 |
| `kma_dataset_grants` | 数据集角色授权 |
| `kma_dataset_query_logs` | 查询执行审计、耗时、行数和缓存命中记录 |

版本、字段、关联和参数均绑定到具体 revision；发布新版本不会改写旧版本。

## 4. 配置说明

### 4.1 基本信息

页面：`数据集编辑`（`web/src/plugin/dataset/form/editor.vue`）。

| 字段 | 说明 |
| --- | --- |
| 名称 | 页面展示名称 |
| Code | 稳定业务标识；看板和报表通过它引用数据集 |
| 描述 | 数据口径和适用范围说明 |
| 状态 | `enabled` 或 `disabled` |
| 类型 | `table` 数据表模式或 `sql` 只读 SQL 模式 |
| 连接别名 | 数据实际执行所使用的 GORM 连接 |
| 缓存 | 是否缓存以及缓存有效期 |
| 查询超时 | 单次查询允许执行的秒数 |
| 最大行数 | 单次返回给调用方的最大数据行数 |

### 4.2 数据表模式

数据表模式通过元数据接口选择连接、主表和字段，也可以配置关联表。关联配置包含关联类型、右表、别名、左右字段和来源别名；服务端会校验标识符、关联方向和支持的连接类型，避免把任意 SQL 片段带入查询。

### 4.3 SQL 模式

SQL 模式只接受查询语句。`解析 SQL` 能提取必填和可选参数，并可连接数据库检测返回列。服务端在执行前仍会进行只读校验、参数绑定和危险语句拦截。

参数示例：

```sql
SELECT department, amount
FROM orders
WHERE status = :status
/* @filter department */
  AND department = :department
/* @end */
```

`:status` 是必填命名参数；`/* @filter department */ ... /* @end */` 包裹的同名条件在参数为空时会整体移除。

### 4.4 字段、参数与授权

- 字段：可配置名称、显示名、类型、维度/指标角色、默认聚合、是否可见、可过滤、可排序和可聚合。
- 参数：可配置名称、显示名、类型、必填、默认值、目标字段和过滤运算符。
- 授权：角色可分别获得 `canDescribe`、`canExecute` 和 `canManage` 能力。
- 数据权限：底层业务表仍受系统 DataScope 约束，数据集授权不能绕过行级数据权限。

## 5. 接口清单

以下路径省略系统前缀 `RouterPrefix`（默认通常为 `/api`）。

### 5.1 数据集管理

- `POST /dataset/createDataset`：创建数据集草稿
- `PUT /dataset/updateDataset`：更新数据集草稿
- `DELETE /dataset/deleteDataset`：删除数据集
- `GET /dataset/getDatasetList`：分页获取数据集列表
- `GET /dataset/findDataset`：获取数据集草稿详情
- `POST /dataset/publishDataset`：发布当前草稿
- `PUT /dataset/updateDatasetFields`：更新草稿字段配置
- `PUT /dataset/updateDatasetParameters`：更新草稿参数配置
- `PUT /dataset/updateDatasetGrants`：更新角色授权

### 5.2 设计与运行

- `POST /dataset/testDataset`：测试尚未发布的草稿
- `GET /dataset/describeDataset`：读取已发布数据集契约
- `POST /dataset/executeDataset`：执行已发布数据集
- `POST /dataset/parseSQL`：解析只读 SQL 参数，可选检测返回列

### 5.3 元数据与审计

- `GET /dataset/getConnections`：获取可用数据库连接别名
- `GET /dataset/getTables`：分页获取连接中的数据表
- `GET /dataset/getColumns`：获取指定数据表字段
- `GET /dataset/getQueryLogs`：分页获取查询审计日志

## 6. 核心业务流程

### 6.1 创建并发布数据集

1. 在数据集列表点击「新建数据集」。
2. 选择数据表或只读 SQL，完成连接和数据源配置。
3. 测试草稿，确认字段和示例数据符合预期。
4. 配置字段语义、运行参数、限制和角色授权。
5. 保存草稿并发布。
6. 看板和报表通过 `code + revision` 描述和执行该版本。

### 6.2 下游执行链路

1. 下游先调用 `describeDataset` 获取字段、参数与能力契约。
2. 组装明细或聚合查询请求并调用 `executeDataset`。
3. Dataset 校验对象授权、参数、字段能力和数据范围。
4. 服务端执行受限查询，应用超时、最大行数和缓存策略。
5. 返回统一列定义、数据行和执行元信息，同时写入审计日志。

## 7. 前端接入说明

插件前端目录：`web/src/plugin/dataset`。

已提供：

- 数据集列表：`view/index.vue`
- 使用说明：`view/guide.vue`
- 数据集编辑器：`form/editor.vue`
- API 封装：`api/dataset.js`
- 数据集编辑与预览工具：`utils/`

菜单由 `initialize/menu.go` 自动播种，隐藏编辑页使用 `datasetEditor` 动态路由，列表页通过该路由进入新建或编辑状态。

## 8. 目录结构

```text
server/plugin/dataset/
├── api/             # HTTP 参数绑定和统一响应
├── config/          # 插件配置结构
├── initialize/      # 建表、菜单、API 与路由初始化
├── model/           # 数据集、版本、字段、参数、授权和日志模型
├── router/          # 私有路由注册
├── service/         # 草稿、发布、元数据、SQL 校验和查询执行
└── plugin.go        # plugin/v2 自注册入口

web/src/plugin/dataset/
├── api/             # 前端请求封装
├── form/            # 数据集编辑器
├── utils/           # 编辑、测量与反馈工具
└── view/            # 列表和使用说明
```

## 9. 常见问题

- **看不到数据集菜单或接口返回 403**：在角色管理中分配数据集菜单和 API 权限，并检查数据集对象授权。
- **看板或报表找不到新数据集**：下游只使用已发布版本，请先发布草稿，并确认状态为启用。
- **SQL 校验失败**：只允许查询语句；不要包含写操作、多语句或未绑定参数。
- **能描述但不能执行**：角色可能只有 `canDescribe`，需要补充 `canExecute`。
- **返回行数少于预期**：检查数据集 `maxRows`、调用方分页和 DataScope 行级数据权限。
- **修改草稿后下游没有变化**：这是版本隔离的预期行为，需要重新发布后下游才会读取新版本。
