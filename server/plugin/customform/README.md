# KMA 自定义表单插件（`customform`）

## 1. 插件简介

`customform` 是 kumo-admin 的动态表单设计、发布和数据采集插件。业务人员可以通过可视化设计器维护表单草稿，发布不可变版本，并按指定版本填写、校验、查询和导出提交数据。

主要能力：

- 可视化表单设计：维护字段、校验规则、选项、布局和表单级配置
- 草稿并发保护：通过修订号避免多个编辑者静默覆盖
- 不可变发布版本：每次发布生成独立快照和校验和
- 版本切换：可指定任一已发布版本作为当前填写版本
- 运行时表单：按表单和发布版本返回稳定的字段契约
- 服务端校验：提交时按版本快照校验字段、类型、必填项和选项
- 提交记录：分页查看提交数据和单条详情
- CSV 导出：按表单字段导出提交记录
- 数据权限：表单定义、版本和提交记录均接入系统 DataScope
- 流程联动：流程节点可固定引用某个已发布表单版本

插件基于标准 `plugin/v2` 体系实现。

## 2. 启用方式

本仓库默认已接入该插件。

如果在其他项目手动接入，请在 `server/plugin/register.go` 中空导入：

```go
import (
    _ "github.com/kumo-group/koauth/plugin/customform"
)
```

插件启动后自动完成：

- 迁移表单定义、发布版本和提交记录表
- 播种「自定义表单」菜单、隐藏业务路由和 API 权限点
- 注册私有路由
- 注册插件使用的字典项

所有接口均为私有接口，使用系统统一鉴权和数据权限中间件。

## 3. 数据表

| 表名 | 用途 |
| --- | --- |
| `custom_form_definitions` | 表单主记录、草稿 Schema、表单配置、修订号和当前发布版本指针 |
| `custom_form_versions` | 不可变的发布版本快照、版本号、来源修订和校验和 |
| `custom_form_submissions` | 绑定表单与具体版本的 JSON 提交数据 |

提交记录始终保存 `versionID` 和 `versionNumber`；切换当前版本不会改变历史记录的解释方式。

## 4. 配置说明

### 4.1 表单基本信息

页面：`表单设计`（`web/src/plugin/customform/form/editor.vue`）。

| 字段 | 说明 |
| --- | --- |
| 表单名称 | 用户可见名称，最长 120 个字符 |
| 表单编码 | 稳定标识，创建后用于业务引用 |
| 表单说明 | 填写目的、适用范围和注意事项 |
| Schema | 字段定义数组 |
| Options | 表单级展示与行为配置 |
| Revision | 草稿修订号，更新时用于并发校验 |

### 4.2 状态与版本

- `draft`：草稿，可继续编辑。
- `published`：至少存在一个发布版本，当前版本可被填写和外部业务引用。
- `archived`：已归档，不再允许继续编辑或填写，但历史版本和提交记录保留。

发布会把当前草稿生成新的不可变版本。版本列表可以把历史发布版本重新设为当前填写版本，但不会改写旧提交数据。

### 4.3 字段 Schema

设计器支持常用文本、长文本、数字、单选、复选、开关、日期等动态字段。每个字段至少包含稳定字段键、显示名和类型，并可配置：

- 是否必填
- 占位提示和默认值
- 选择项
- 类型相关的校验规则

服务端在保存 Schema 和接收提交时都会校验定义，不能只依赖前端控件校验。

## 5. 接口清单

以下路径省略系统前缀 `RouterPrefix`（默认通常为 `/api`）。

### 5.1 表单定义与版本

- `POST /customForm/definition`：创建表单定义
- `PUT /customForm/definition`：更新表单草稿
- `GET /customForm/definition`：获取表单定义详情
- `GET /customForm/definitions`：分页获取表单列表
- `POST /customForm/publish`：发布当前草稿为新版本
- `GET /customForm/versions`：获取发布版本列表
- `POST /customForm/activateVersion`：切换当前填写版本
- `PUT /customForm/archive`：归档表单
- `GET /customForm/runtime`：获取当前或指定发布版本的运行时表单

### 5.2 提交与导出

- `POST /customForm/submissions`：按发布版本提交表单数据
- `GET /customForm/submissions`：分页获取提交记录
- `GET /customForm/submission`：获取单条提交详情
- `GET /customForm/submissions/export`：导出提交记录 CSV

## 6. 核心业务流程

### 6.1 设计与发布

1. 在表单管理页点击「新建表单」。
2. 填写名称、编码和说明，在设计器添加字段和校验。
3. 保存草稿；后续编辑携带当前 `revision` 防止覆盖他人修改。
4. 使用预览检查填写效果。
5. 发布草稿，生成不可变的版本快照。
6. 如果存在多个发布版本，可在版本列表切换当前填写版本。

### 6.2 填写与提交

1. 填写页调用 `runtime` 获取当前或指定版本。
2. 前端按 Schema 渲染控件并进行即时校验。
3. 提交时携带 `formID`、`versionID` 和字段数据。
4. 服务端再次读取版本快照并校验后写入提交记录。
5. 管理员在提交记录页查看详情或导出 CSV。

### 6.3 与流程管理联动

流程的人工节点可在「表单中心」模式选择已发布表单版本。流程保存时固定 `formID + versionID`，运行时按这个不可变版本展示和校验；表单后续发布新版本不会悄悄改变已保存流程。

## 7. 前端接入说明

插件前端目录：`web/src/plugin/customform`。

已提供：

- 表单管理：`view/index.vue`
- 表单设计器：`form/editor.vue`
- 填写页面：`view/fill.vue`
- 提交记录：`view/submissions.vue`
- Schema 渲染与规范化：`utils/schema.js`
- API 封装：`api/form.js`

菜单由 `initialize/menu.go` 自动播种。编辑、填写和提交记录都是隐藏动态路由，通过表单列表的操作按钮进入，并保持「表单管理」菜单高亮。

## 8. 目录结构

```text
server/plugin/customform/
├── api/             # 表单、版本、提交和导出接口
├── config/          # 插件配置结构
├── initialize/      # 建表、菜单、字典、API 与路由初始化
├── model/           # 定义、版本、提交及请求响应模型
├── router/          # 读写路由分组
├── service/         # Schema、发布、版本切换和提交校验
└── plugin.go        # plugin/v2 自注册入口

web/src/plugin/customform/
├── api/             # 前端请求封装
├── assets/          # 插件图标
├── form/            # 表单设计器
├── utils/           # Schema 处理工具
└── view/            # 列表、填写和提交记录页面
```

## 9. 常见问题

- **保存时提示修订冲突**：草稿已经被其他用户更新，请重新加载最新数据后再编辑。
- **填写页提示没有可用版本**：表单还未发布、已归档，或请求的 `versionID` 不属于该表单。
- **修改设计后填写页没有变化**：填写页使用已发布版本，需要保存并重新发布草稿。
- **切换版本后历史提交显示异常**：查看历史记录时应按每条记录的 `versionID` 解释，不能统一套当前版本。
- **流程节点选不到表单**：只展示已经发布且当前有有效版本的表单。
- **导出为空**：检查筛选的表单 ID、DataScope 范围以及该表单是否已有提交记录。
