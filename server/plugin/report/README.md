# KMA 自定义报表插件（`report`）

## 1. 插件简介

`report` 是基于已发布 Dataset 版本的自定义报表插件，提供报表列表、内容块编排、查询参数、版本发布、预览、异步导出、定时调度和邮件投递能力。

主要能力：

- 报表列表分页展示全部内容，查看和编辑进入独立详情路由
- 文本、明细表、分组表、交叉表、统计值和图表六类内容块
- 查询参数绑定多个内容块的 Dataset 参数
- 页面纸张、方向、边距、页眉、页脚、块宽度和分页设置
- 草稿、不可变发布版本、启停、复制和历史版本回滚
- CSV、Excel、Excel 分 Sheet 和 PDF 异步导出
- Excel 导出保留报表结构并把图表绘制为图片
- Cron 调度、固定参数、时区和邮件收件人
- 角色级查看、编辑、管理、导出和调度授权
- 队列、并发、超时、行数、文件大小和产物保留限制

报表定义不接受原始 SQL，所有数据访问由 Dataset 统一控制。

## 2. 启用方式

本仓库默认已接入。其他项目可在 `server/plugin/register.go` 中空导入：

```go
import (
    _ "github.com/kumo-group/koauth/plugin/report"
)
```

启动时自动完成表结构迁移和校验、运行配置加载、产物目录安全检查、菜单/按钮/API 播种、路由注册，并启动导出 Worker、投递 Worker、调度器和配置热更新。两个 Worker 可在报表配置页独立停用，配置热更新后不再扫描各自的任务表。启用时优先由同实例入队事件唤醒，30 秒低频轮询仅用于跨实例和漏通知兜底。

PDF 运行节点需要 Chrome/Chromium 与中文字体，可通过 `REPORT_CHROMIUM_PATH` 指定浏览器。定时邮件投递需要系统邮件配置支持 TLS 或 STARTTLS。

## 3. 数据表

| 表名 | 用途 |
| --- | --- |
| `kma_reports` | 报表主记录、状态、乐观锁和草稿/发布版本指针 |
| `kma_report_revisions` | 不可变定义快照、契约哈希和发布时间 |
| `kma_report_grants` | 角色级对象授权 |
| `kma_report_runs` | 手工/调度导出任务、状态、行数和错误 |
| `kma_report_artifacts` | 导出产物位置、校验和、大小和过期时间 |
| `kma_report_schedules` | Cron、时区、格式、参数、收件人和运行身份 |
| `kma_report_delivery_logs` | 邮件 outbox、重试和投递结果 |
| `kma_report_configs` | 单行运行限制 |

## 4. 配置说明

### 4.1 报表与内容块

页面：`web/src/plugin/report/view/index.vue`；内容块编辑器：`components/block-editor.vue`。

报表设置包括名称、Code、描述、纸张、方向、边距、页眉、页脚、查询参数和角色授权。内容块支持：

| 类型 | 用途 |
| --- | --- |
| `text` | 静态说明文本 |
| `table` | 明细数据表 |
| `group_table` | 带分组和小计的数据表 |
| `pivot` | 行维度、列维度、数值指标交叉表 |
| `stat` | 单值统计 |
| `chart` | 趋势、面积、柱状、饼、环形和散点图 |

数据块可以锁定 Dataset 发布版本；未锁定时读取当前发布版本。查询参数通过 `blockKey + parameter` 绑定到内容块。

### 4.2 导出格式

- `csv`：逐行数据导出
- `xlsx`：不按内容块分 Sheet 的 Excel
- `xlsx_sheets`：每个内容块独立 Sheet 的 Excel
- `pdf`：按页面配置渲染 PDF

两种 Excel 格式都会渲染图表内容；图表不是空表占位。

### 4.3 运行限制默认值

| 字段 | 默认值 |
| --- | ---: |
| `artifactLocalPath` | `uploads/report-artifacts` |
| `maxBlocks` / `maxParameters` / `maxGrants` | 20 / 50 / 100 |
| `previewRows` | 500 |
| `maxExportRows` / `maxPDFRows` | 100000 / 10000 |
| `exportWorkerEnabled` / `deliveryWorkerEnabled` | true / true |
| `maxConcurrentExports` / `maxExportsPerUser` | 4 / 2 |
| `maxQueuedExports` | 1000 |
| `maxSchedulesPerReport` | 50 |
| `exportTimeout` | 600 秒 |
| `artifactRetentionDays` / `maxFileSizeMB` | 7 / 100 |

配置页：`web/src/plugin/report/view/config.vue`。本地产物目录必须位于公开静态目录之外。

## 5. 接口清单

以下路径省略系统前缀 `RouterPrefix`。

### 5.1 报表管理

- `POST /report/createReport`：创建报表
- `PUT /report/updateReport`：更新草稿和授权
- `DELETE /report/deleteReport`：删除报表
- `GET /report/getReportList`：分页获取报表列表
- `GET /report/findReport`：获取报表详情
- `POST /report/publishReport`：发布报表
- `PUT /report/setReportEnabled`：启用/停用
- `POST /report/rollbackReport`：从历史版本恢复为新草稿
- `POST /report/copyReport`：复制报表
- `GET /report/getRevisionList`：获取版本历史
- `POST /report/previewReport`：预览草稿或发布版本

### 5.2 导出与调度

- `POST /report/createExport`：创建异步导出任务
- `POST /report/cancelRun`：取消任务
- `GET /report/getRunList`：获取任务列表
- `GET /report/findRun`：获取任务及投递详情
- `GET /report/downloadArtifact`：鉴权下载产物
- `POST /report/saveSchedule`：创建或更新调度
- `DELETE /report/deleteSchedule`：删除调度
- `GET /report/getScheduleList`：获取调度列表
- `GET /report/getReportConfig` / `PUT /report/updateReportConfig`：运行配置

## 6. 核心业务流程

1. 新建报表并配置页面、参数和授权。
2. 添加内容块，选择已发布 Dataset，配置查询、列、交叉表或图表映射。
3. 预览草稿，确认各内容块数据和布局。
4. 保存并发布；导出和调度只使用可用的发布版本。
5. 导出请求进入队列，Worker 在原请求用户和角色身份下执行 Dataset。
6. 成功后记录私有产物，用户通过鉴权接口下载。
7. 调度器按 Cron 入队；投递 Worker 从 outbox 读取并发送邮件，失败按退避策略重试。

## 7. 前端接入说明

插件前端目录：`web/src/plugin/report`。

- `view/index.vue`：报表列表、独立详情、编辑、预览、导出、版本和调度
- `view/config.vue`：运行限制
- `components/block-editor.vue`：内容块编辑
- `components/report-renderer.vue`：报表内容渲染
- `components/parameter-input.vue`：运行参数输入
- `api/report.js`：请求与鉴权下载封装

静态路由：`reportCenter/customReport/:id/view` 和 `reportCenter/customReport/:id/edit`。

## 8. 目录结构

```text
server/plugin/report/
├── api/ initialize/ model/ router/ service/ config/ gen/
├── plugin/ plugin.go

web/src/plugin/report/
├── api/ components/ utils/ view/
```

## 9. 常见问题

- **不能新增/设置/保存报表**：确认前端没有把 Vue 响应式代理交给 `structuredClone`，请求体应先规范化为普通对象。
- **预览没有数据**：确认 Dataset 已发布、参数完整，并具备 Dataset 执行权限。
- **Excel 空白或没有图表**：使用 `xlsx` 或 `xlsx_sheets`，并检查导出任务详情中的错误与行数。
- **PDF 导出失败**：检查 Chromium 路径、中文字体、进程权限和 PDF 最大行数。
- **任务长期排队**：检查 Worker 日志、队列上限、单用户并发和实例总并发。
- **邮件投递失败**：检查 SMTP TLS、收件人、调度运行身份以及 delivery 日志。
- **多实例下载不到文件**：本地产物目录必须使用共享卷，或切换为所有实例可访问的私有对象存储。
